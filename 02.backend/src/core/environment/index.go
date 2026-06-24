package environment

type EnvConsole struct {
	Main     string
	API      string
	TestCase EnvConsoleTestCase
}

type EnvConsoleTestCase struct {
	Functions string
	API       string
	Web       string
}

type IEnv struct {
	Name              string
	APHS              string
	Language          string
	Root              string
	Console           EnvConsole
	FunctionSourceDir string
	LogMonitoringDir  string
}

var Env = IEnv{
	Root: "/",
	Console: EnvConsole{
		Main: "/",
		API:  "/__api",
	},
}
