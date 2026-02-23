package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Client ClientConf `yaml:"client"`
}

type ClientConf struct {
	Scheme string `yaml:"scheme"`
	Host   string `yaml:"host"`
	Path   string `yaml:"path"`
}

// IsEmpty TODO: проверка поверхностная, пока не решил как можно проверять целостность данных в конфигурационном файле
func (c *Config) IsEmpty() bool {
	a := ClientConf{}
	if c.Client == a {
		return true
	}
	return false
}

func GetConfig() (*Config, error) {
	confPath := flag.String("pathConfig", "/../config.yml", "Path to configuration file relative to main")
	flag.Parse()

	_, filename, _, _ := runtime.Caller(1)                              // узнаем полный путь до main файла
	absolutePath, _ := filepath.Abs(filepath.Dir(filename) + *confPath) // вычисляем путь конфигурационного файла относительно main файла

	conf := &Config{}
	data, err := os.ReadFile(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("error reading configuration file: %w", err)
	}
	err = yaml.Unmarshal(data, conf)
	if err != nil {
		return nil, fmt.Errorf("error unmarshal configuration data: %w", err)
	}

	if conf.IsEmpty() {
		return nil, fmt.Errorf("configuration file is empty: %+v", conf)
	}

	return conf, nil
}
