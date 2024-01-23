package cdc_bak

import (
	"database/sql"
	"devops.aishu.cn/AISHUDevOps/AnyFabric/_git/go-frame/core/transport/confluentx/kafka"
	"encoding/json"
	"fmt"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/google/uuid"
	goredislib "github.com/redis/go-redis/v9"
	"github.com/robfig/cron"
	"log"
	"reflect"
	"sync"
	"time"
)

// 第一个占位符是库名，第二个占位符是表名
const topicTemplate = `af.cdc.%s.%s`

type Source struct {
	once   sync.Once
	cronWg sync.WaitGroup

	publisher *kafka.Publisher
	db        *sql.DB
	cron      *cron.Cron
	rs        *redsync.Redsync

	cronMap map[string]*CornConf
}

func InitSource(config *SourceConf) (s *Source, err error) {
	source := &Source{
		once:   sync.Once{},
		cronWg: sync.WaitGroup{},
		cron:   cron.New(),
	}
	source.once.Do(func() {
		//publisherMap := make(map[string]*kafka.Publisher, len(config.Sources))
		publisher, err := kafka.NewPublisher(
			kafka.PublisherConfig{
				Brokers:   config.Brokers,
				Username:  config.KafkaUser,
				Password:  config.KafkaPassword,
				Marshaler: kafka.DefaultMarshaler{},
			},
		)
		if err != nil {
			log.Printf("failed to create publisher, err info: %v", err.Error())
			return
		}
		source.publisher = publisher

		cronMap := make(map[string]*CornConf)
		for _, source := range config.Sources.Source {
			key := fmt.Sprintf(topicTemplate, config.Sources.DB, source.Table)
			cronMap[key] = source
		}
		s.cronMap = cronMap
	})

	client := goredislib.NewClient(&goredislib.Options{
		Addr:     config.RedisConfig.Host,
		Password: config.RedisConfig.Pass,
	})
	pool := goredis.NewPool(client) // or, pool := redigo.NewPool(...)

	// Create an instance of redisync to be used to obtain a mutual exclusion
	// lock.
	source.rs = redsync.New(pool)

	dsn := "%s:%s@tcp(%s:%v)/%s?charset=utf8mb4&parseTime=true&loc=Local"
	db, err := sql.Open("mysql", fmt.Sprintf(dsn, config.Sources.Username, config.Sources.Password, config.Sources.Host, config.Sources.Port, config.Sources.DB))
	if err != nil {
		log.Printf("failed to open db, err info: %v", err.Error())
		return
	}
	source.db = db

	return source, nil
}

func (s *Source) Start() {
	for topic := range s.cronMap {
		log.Printf("listen topic [%s] started...\n", topic)
		t := topic
		database := "database"
		table := s.cronMap[topic].Table
		column := s.cronMap[topic].Column
		go func() {
			run := true
			for run {
				// 监听 group id 数量
				newGroupIds := s.listenTopicGroupIds(t)
				if len(newGroupIds) > 0 {
					s.doFullSync(database, table, column, t, newGroupIds)
				}
				// 同步完成，或者无需同步，休眠30秒启动下一轮
				time.Sleep(30 * time.Second)
			}
		}()
	}
	// go s.listenTopicGroupIds()
	go s.dispatchCron()
	select {}
}

// doFullSync 发起全量同步
func (s *Source) doFullSync(database, table, column, topic string, newGroupIds []string) {
	// TODO 将新增的topic写入cdc_task，发起全量同步
	mutex := s.rs.NewMutex(topic)
	var lockErr error
	lockErr = mutex.Lock()
	for lockErr != nil {
		log.Printf("mutex.Lock topic [%s] failed, err info: %v", topic, lockErr.Error())
		time.Sleep(5 * time.Second)
		// 自旋获取锁，阻塞
		lockErr = mutex.Lock()
	}

	rowData := make([]map[string]interface{}, 0)
	source, err := s.db.Query("SELECT * FROM ?;", table)
	if err != nil {
		log.Printf("failed to query cron cdc_task, topic: %s, err info: %s", topic, err.Error())
		return
	}
	defer source.Close()

	columns, _ := source.Columns()
	columnTypes, _ := source.ColumnTypes()

	values := make([]interface{}, len(columns))
	for i := range values {
		values[i] = new(interface{})
	}

	for source.Next() {
		if err := source.Scan(values...); err != nil {
			log.Fatal(err)
		}
		row := make(map[string]interface{})
		for i, col := range values {
			colValue := reflect.ValueOf(col).Elem().Interface()
			colType := columnTypes[i].DatabaseTypeName()
			fmt.Printf("columns[%v]: %v, colType: %s, colValue: %s\n", i, columns[i], colType, colValue)
			switch colType {
			case "INT", "BIGINT":
				if v, ok := colValue.(int); ok {
					row[columns[i]] = v
				}
			case "VARCHAR", "CHAR":
				if v, ok := colValue.([]uint8); ok {
					row[columns[i]] = string(v)
				}
			case "DATETIME", "DATE":
				if v, ok := colValue.(time.Time); ok {
					row[columns[i]] = v
				}
			default:
				row[columns[i]] = colValue
			}
		}
		rowData = append(rowData, row)
	}

	var latestRecord map[string]interface{}
	if len(rowData) > 0 {
		latestRecord = rowData[len(rowData)-1]
	}
	var id string
	var updatedAt time.Time
	if v, ok := latestRecord["id"]; ok {
		id = v.(string)
	}
	if v, ok := latestRecord["updatedAt"]; ok {
		updatedAt = v.(time.Time)
	}
	// s.updateTask(topic, column, id , updatedAt)
	tasks := make([]*Task, 0, len(newGroupIds))
	for _, groupId := range newGroupIds {
		task := &Task{
			Database:  database,
			Table:     table,
			Columns:   column,
			Topic:     topic,
			GroupId:   groupId,
			Id:        id,
			UpdatedAt: updatedAt,
		}
		tasks = append(tasks, task)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return
	}
	if err := s.createTask(tx, tasks); err != nil {
		tx.Rollback()
		return
	}

	syncMessages := make([]*SyncMessage, 0, len(rowData))
	for i, data := range rowData {
		syncMessages[i] = &SyncMessage{
			GroupIds:  newGroupIds,
			Data:      data,
			DB:        database,
			Schema:    "",
			Table:     table,
			Operation: "c",
			TimeStamp: time.Now().UnixMilli(),
		}
	}
	if err := s.packAndPublishMsg(topic, syncMessages...); err != nil {
		tx.Rollback()
		return
	}
	tx.Commit()

	mutex.Unlock()
}

// createTask 定时任务表创建记录
func (s *Source) createTask(tx *sql.Tx, tasks []*Task) error {
	query := "INSERT INTO cdc_task VALUES(?, ?, ?, ?, ?, ?, ?)"
	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, task := range tasks {
		_, err := stmt.Exec(task.Database, task.Table, task.Columns, task.Topic, task.GroupId, task.Id, task.UpdatedAt)
		if err != nil {
			return err
		}
	}
	return nil
}

// listenTopicGroupIds 监听指定 topic 下的 group id，如果有新增的，放到切片中返回
func (s *Source) listenTopicGroupIds(topic string) []string {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("recover from err: %v", err)
		}
	}()
	newGroupIds := make([]string, 0)

	groupIds, err := s.publisher.ListTopicGroupIds(topic)
	if err != nil {
		log.Printf("publisher listen topic group ids failed, err info: %s", err.Error())
		return newGroupIds
	}

	// 查询数据库中对应topic的所有group id
	rows, err := s.db.Query("SELECT `group_id` FROM cdc_task WHERE topic = ?;", topic)
	if err != nil {
		log.Printf("publisher query topic group ids failed, topic: %s, err info: %s", "topic", err.Error())
		return newGroupIds
	}

	groupsInDB := make(map[string]struct{}, 0)
	for rows.Next() {
		var groupId string
		if err := rows.Scan(&groupId); err != nil {
			log.Printf("publisher query db topic group ids failed, topic: %s, err info: %s", topic, err.Error())
			continue
		}
		groupsInDB[groupId] = struct{}{}
	}

	if len(groupsInDB) < len(groupIds) {
		for _, group := range groupIds {
			if _, ok := groupsInDB[group]; !ok {
				newGroupIds = append(newGroupIds, group)
			}
		}
	}
	return newGroupIds
}

// dispatchCron 分发定时任务（增量同步）
func (s *Source) dispatchCron() {
	s.cronWg.Add(len(s.cronMap))
	for t, job := range s.cronMap {
		topic := t
		c := job
		go func() {
			defer s.cronWg.Done()
			if err := s.cron.AddFunc(c.Expression, func() {
				// 查询数据库，发送消息
				// 查询同步任务表
				tasks, err := s.queryTask(topic)
				if err != nil {
					return
				}
				if len(tasks) == 0 {
					log.Printf("topic [%s] not found from cdc_task, waiting for init...", topic)
					return
				}
				id := tasks[0].Id
				updatedAt := tasks[0].UpdatedAt

				// 查询源数据表
				// 1.select * from source ... -> 多条记录
				countRows, err := s.db.Query("SELECT COUNT(*) FROM ? WHERE ((updated_at = ? AND id > ?) OR updated_at > ?) AND updated_at < ? ORDER BY updated_at, id ASC", c.Table, updatedAt, id, updatedAt, updatedAt)
				if err != nil {
					log.Printf("failed to query db, err info: %v\n", err.Error())
					return
				}
				var count int64
				for countRows.Next() {
					countRows.Scan(&count)
				}
				// 比较是否需要执行增量同步任务
				if count == 0 {
					// 无需执行，直接返回
					log.Printf("topic [%s] is already updated to id: %v, updatedAt: %v, no need to sync", topic, id, updatedAt)
					return
				}

				// 需要执行
				mutex := s.rs.NewMutex(topic)
				if lockErr := mutex.Lock(); lockErr != nil {
					// 增量同步获取锁失败，两种可能
					// 1.增量同步进行中，本次增量冲突，放弃。
					// 2.全量同步进行中，阻塞当前增量同步，也直接放弃，等待下一次增量同步。
					log.Printf("mutex.Lock topic [%s] failed err info: %v", topic, err.Error())
					return
				}
				defer mutex.Unlock()

				rowData := s.querySourceTable(c.Table, topic, id, updatedAt)

				// TODO 更新task表，发送消息到队列
				syncMessages := make([]*SyncMessage, 0, len(rowData))
				for i, data := range rowData {
					syncMessages[i] = &SyncMessage{
						GroupIds:  nil,
						Data:      data,
						DB:        "",
						Schema:    "",
						Table:     "",
						Operation: "",
						TimeStamp: 0,
					}
				}
				if err := s.packAndPublishMsg(topic, syncMessages...); err != nil {
					log.Printf("s.packAndProduceMsg failed, topic [%s], err info: %s", topic, err.Error())
					return
				}

			}); err != nil {
				log.Printf("failed to add cron, err info: %s", err.Error())
				return
			}
		}()
	}
	s.cronWg.Wait()
	s.cron.Start()
}

// querySourceTable 查询源数据表
func (s *Source) querySourceTable(table, topic, id string, updatedAt time.Time) (rowData []map[string]interface{}) {
	rowData = make([]map[string]interface{}, 0)

	source, err := s.db.Query("SELECT * FROM ? WHERE ((updated_at = ? AND id > ?) OR updated_at > ?) AND updated_at < ? ORDER BY updated_at, id ASC", table, updatedAt, id, updatedAt, updatedAt)
	if err != nil {
		log.Printf("failed to query cron cdc_task, topic: %s, err info: %s", topic, err.Error())
		return
	}
	defer source.Close()

	// 2.根据配置字段动态映射结构体
	columns, _ := source.Columns()
	columnTypes, _ := source.ColumnTypes()

	values := make([]interface{}, len(columns))
	for i := range values {
		values[i] = new(interface{})
	}

	for source.Next() {
		if err := source.Scan(values...); err != nil {
			log.Fatal(err)
		}
		row := make(map[string]interface{})
		for i, col := range values {
			colValue := reflect.ValueOf(col).Elem().Interface()
			colType := columnTypes[i].DatabaseTypeName()
			fmt.Printf("columns[%v]: %v, colType: %s, colValue: %s\n", i, columns[i], colType, colValue)
			switch colType {
			case "INT", "BIGINT":
				if v, ok := colValue.(int); ok {
					row[columns[i]] = v
				}
			case "VARCHAR", "CHAR":
				if v, ok := colValue.([]uint8); ok {
					row[columns[i]] = string(v)
				}
			case "DATETIME", "DATE":
				if v, ok := colValue.(time.Time); ok {
					row[columns[i]] = v
				}
			default:
				row[columns[i]] = colValue
			}
		}
		rowData = append(rowData, row)
	}
	return
}

// queryTask 查询任务表
func (s *Source) queryTask(topic string) (tasks []*Task, err error) {
	tasks = make([]*Task, 0)
	rows, err := s.db.Query("SELECT `group_id`, `id`, `updated_at` FROM cdc_task WHERE `topic` = ? ORDER BY `id` desc `updated_at` desc limit 1;", topic)
	if err != nil {
		log.Printf("failed to query cron cdc_task, topic: %s, err info: %s", "topic", err.Error())
		return
	}
	defer rows.Close()

	for rows.Next() {
		var task *Task
		if err := rows.Scan(&task.Database, &task.Table, &task.Columns, &task.Topic, &task.GroupId, &task.Id, &task.UpdatedAt); err != nil {
			log.Printf("failed to scan result to task, err info: %s\n", err.Error())
			return
		}
		tasks = append(tasks, task)
	}
	return
}

func (s *Source) updateTask(topic string) {

}

func (s *Source) packAndPublishMsg(topic string, messages ...*SyncMessage) error {
	msgs := make([]*kafka.Message, 0, len(messages))
	for i, message := range messages {
		bytes, _ := json.Marshal(message)
		msgs[i] = &kafka.Message{
			UUID:     uuid.NewString(),
			Metadata: nil,
			Payload:  bytes,
		}
	}
	return s.publisher.Publish(topic, msgs...)
}

func (s *Source) Stop() {
	s.db.Close()
	s.cron.Start()
	s.publisher.Close()
}
