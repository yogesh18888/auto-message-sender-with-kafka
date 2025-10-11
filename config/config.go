package config

import (
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v2"
)

func LoadConfig(filename string) *Config {
	var ServerConfig Config
	bytes, err := ioutil.ReadFile(filename)
	if err != nil {
		fmt.Println("Config file could not be read.")
	}
	err = yaml.Unmarshal(bytes, &ServerConfig)
	if err != nil {
		fmt.Println(err.Error())
	}

	return &ServerConfig
}

type HttpServerConfig struct {
	Port int `yaml:"port"`
}

type DBServerConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type RedisConfig struct {
	Address string `yaml:"address"`
	Port    int    `yaml:"port"`
	DB      int    `yaml:"db"`
}

type Config struct {
	// The following attributes are initialized from the server.yaml file
	HttpServerConfig   *HttpServerConfig `yaml:"httpserver"`
	DBServerConfig     *DBServerConfig   `yaml:"postgresql"`
	RedisConfig        *RedisConfig      `yaml:"redis"`
	MsgSendingInterval *int              `yaml:"msg_sending_interval"`
	Environment        *string           `yaml:"env"`
}
