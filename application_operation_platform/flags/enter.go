package flags

import (
	"application_operation_platform/global"
	"flag"
	"os"

	"github.com/sirupsen/logrus"
)

type FlagOptions struct {
	File    string
	Version bool
	DB      bool
	Menu    string
	Type    string
	Value   string
}

var Options FlagOptions

func init() {
	flag.StringVar(&Options.File, "f", "settings.yaml", "配置文件路径")
	flag.BoolVar(&Options.Version, "vv", false, "打印当前版本")
	flag.BoolVar(&Options.DB, "db", false, "迁移表结构")
	flag.StringVar(&Options.Menu, "m", "", "菜单 user")
	flag.StringVar(&Options.Type, "t", "", "类型 create list")
	flag.StringVar(&Options.Value, "v", "", "操作值")
}

func RegisterCommand() {
	var user User
	registerCommand("user", "create", "创建用户", func() {
		user.Create(Options.Value)
	})

	registerCommand("user", "list", "用户列表", nil)
}

// ./main -db
// ./main -vv

type Command struct {
	Menu  string
	Type  string
	Value string
	Help  string
	Func  func()
}

var Commands = map[string]*Command{}

func registerCommand(menu, subMenu, help string, fun func()) {
	Commands[menu] = &Command{
		Menu: menu,
		Type: subMenu,
		Help: help,
		Func: fun,
	}
}

func Run() {
	flag.Parse() // 解析命令行参数
	if Options.DB {
		Migrate()
		os.Exit(0)
	}
	Migrate() // 迁移表结构
	if Options.Version {
		logrus.Infof("当前版本 %s,commit: %s,build time: %s", global.Version, global.Commit, global.BUildTime)
		os.Exit(0)
	}

	switch Options.Menu {
	case "user":
		var user User
		switch Options.Type {
		case "create":
			user.Create(Options.Value)
			os.Exit(0)
		case "list":
			user.List()
			os.Exit(0)
		default:
			logrus.Fatalf("用户子菜单不正确")
		}
	case "":

	default:
		logrus.Fatalf("菜单项不正确")

	}

}
