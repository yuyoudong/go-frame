package cdc

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/robfig/cron"
	"github.com/segmentio/kafka-go"
	"log"
)

type DataSyncSDK struct {
	db        *sql.DB
	reader    *kafka.Reader
	writer    *kafka.Writer
	cron      *cron.Cron
	tableName string
}

type Message struct {
	Operation string `json:"operation"`
	Data      []byte `json:"data"`
}

func NewDataSyncSDK(db *sql.DB, kafkaAddr string, topic string, tableName string) *DataSyncSDK {
	config := kafka.ReaderConfig{
		Brokers:  []string{kafkaAddr},
		Topic:    topic,
		GroupID:  "my-group",
		MinBytes: 10e3, // 最小读取字节数
		MaxBytes: 10e6, // 最大读取字节数
	}

	reader := kafka.NewReader(config)

	writer := kafka.Writer{
		Addr:  kafka.TCP(kafkaAddr),
		Topic: topic,
	}

	c := cron.New()

	return &DataSyncSDK{
		db:        db,
		reader:    reader,
		writer:    &writer,
		cron:      c,
		tableName: tableName,
	}
}

func (sdk *DataSyncSDK) StartFullSync() {
	rows, err := sdk.db.Query(fmt.Sprintf("SELECT * FROM %s", sdk.tableName))
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var data []byte
		if err := rows.Scan(&id, &data); err != nil {
			log.Fatal(err)
		}

		msg := Message{
			Operation: "insert",
			Data:      data,
		}

		msgBytes, err := json.Marshal(msg)
		if err != nil {
			log.Fatal(err)
		}

		err = sdk.writer.WriteMessages(context.Background(), kafka.Message{
			Key:   []byte(fmt.Sprintf("%d", id)),
			Value: msgBytes,
		})
		if err != nil {
			log.Fatal(err)
		}
	}
}

func (sdk *DataSyncSDK) StartIncrementalSync(cronExpr string) {
	err := sdk.cron.AddFunc(cronExpr, func() {
		var maxID int
		err := sdk.db.QueryRow(fmt.Sprintf("SELECT MAX(id) FROM %s", sdk.tableName)).Scan(&maxID)
		if err != nil {
			log.Fatal(err)
		}

		var lastID int
		//_, err = sdk.reader.FetchMessage(context.Background(), kafka.Message{Key: []byte("last_id"),}, func(ctx context.Context, msg kafka.Message) error {
		//	lastID, _ = strconv.Atoi(string(msg.Value))
		//	return nil
		//})

		sdk.reader.FetchMessage(context.Background())
		//if err != nil && err != kafka.ErrNoData {
		//	log.Fatal(err)
		//}

		rows, err := sdk.db.Query(fmt.Sprintf("SELECT * FROM %s WHERE id > %d AND id <= %d", sdk.tableName, lastID, maxID))
		if err != nil {
			log.Fatal(err)
		}
		defer rows.Close()

		for rows.Next() {
			var id int
			var data []byte
			if err := rows.Scan(&id, &data); err != nil {
				log.Fatal(err)
			}

			msg := Message{
				Operation: "insert",
				Data:      data,
			}

			msgBytes, err := json.Marshal(msg)
			if err != nil {
				log.Fatal(err)
			}

			err = sdk.writer.WriteMessages(context.Background(), kafka.Message{
				Key:   []byte(fmt.Sprintf("%d", id)),
				Value: msgBytes,
			})
			if err != nil {
				log.Fatal(err)
			}
		}

		err = sdk.writer.WriteMessages(context.Background(), kafka.Message{
			Key:   []byte("last_id"),
			Value: []byte(fmt.Sprintf("%d", maxID)),
		})
		if err != nil {
			log.Fatal(err)
		}
	})

	if err != nil {
		log.Fatal(err)
	}

	sdk.cron.Start()
}

func (sdk *DataSyncSDK) StopIncrementalSync() {
	sdk.cron.Stop()
}

func (sdk *DataSyncSDK) ConsumeMessages() {
	for {
		m, err := sdk.reader.ReadMessage(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		var msg Message
		err = json.Unmarshal(m.Value, &msg)
		if err != nil {
			log.Fatal(err)
		}

		switch msg.Operation {
		case "insert":
			// TODO: 处理插入操作
			log.Printf("Received insert message: key = %s, value = %s\n", string(m.Key), string(msg.Data))
		case "update":
			// TODO: 处理更新操作
			log.Printf("Received update message: key = %s, value = %s\n", string(m.Key), string(msg.Data))
		case "delete":
			// TODO: 处理删除操作
			log.Printf("Received delete message: key = %s\n", string(m.Key))
		default:
			log.Printf("Unknown operation: %s\n", msg.Operation)
		}
	}
}

func (sdk *DataSyncSDK) Close() {
	sdk.reader.Close()
	sdk.writer.Close()
	sdk.cron.Stop()
}
