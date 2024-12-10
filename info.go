package af_go_frame

var _ AppInfo = new(Application)

// AppInfo is application context value.
type AppInfo interface {
	ID() string
	Name() string
	Version() string
	// Metadata() map[string]string
	//Endpoint() []string
}

type Application struct {
	ServerName    string
	ServerVersion string
	Addr          string
	ConfPath      string
}

func (app *Application) Name() string {
	return app.ServerName
}

func (app *Application) Version() string {
	return app.ServerVersion
}

func (app *Application) ID() string {
	return app.ServerName + app.Addr
}
