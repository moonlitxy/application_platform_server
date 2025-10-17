package config

type Config struct {
	DB        DB       `yaml:"db"`
	Logger    Logger   `yaml:"logger"`
	Redis     Redis    `yaml:"redis"`
	System    System   `yaml:"system"`
	Jwt       JWT      `yaml:"jwt"`
	WhiteList []string `yaml:"whiteList"`
	OAuth     OAuth    `yaml:"oauth"`
}

type DB struct {
	Mode            string `yaml:"mode"`
	DbName          string `yaml:"db_name"`
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	MaxIdleConns    int    `yaml:"maxIdleConns"`
	MaxOpenConns    int    `yaml:"maxOpenConns"`
	ConnMaxLifetime int    `yaml:"connMaxLifetime"`
}

type Logger struct {
	Format  string `yaml:"format"`
	AppName string `yaml:"appName"`
	Level   string `yaml:"level"`
	LogPath string `yaml:"logPath"`
	LogFile string `yaml:"logFile"`
}

type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type System struct {
	Mode    string `yaml:"mode"`
	WebAddr string `yaml:"webAddr"`
}

type JWT struct {
	Secret  string `yaml:"secret"`
	Issuer  string `yaml:"issuer"`
	Expires int    `yaml:"expires"` // 单位为秒
}

type OAuth struct {
	BaseURL      string `yaml:"base_url"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}
