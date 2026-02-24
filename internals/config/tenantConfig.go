package config

import (
	"fmt"

	"github.com/joho/godotenv"
)

type TenantConfig struct {
	TenantCode string
	Driver     string
	Host       string
	Port       string
	User       string
	Pass       string
	DBName     string
}

type TenantConfigLoader struct{}

func NewTenantConfigLoader() *TenantConfigLoader {
	return &TenantConfigLoader{}
}

func (l *TenantConfigLoader) Load(code string) (*TenantConfig, error) {
	env, err := godotenv.Read(fmt.Sprintf("%s.env", code))
	if err != nil {
		return nil, fmt.Errorf("tenant code : %s, not found", code)
	}

	return &TenantConfig{
		TenantCode: env["TENANT_CODE"],
		Driver:     env["DRIVER"],
		Host:       env["HOST"],
		Port:       env["PORT"],
		User:       env["USER"],
		Pass:       env["PASSWORD"],
		DBName:     env["DBNAME"],
	}, nil
}
