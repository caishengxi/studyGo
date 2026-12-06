package config

import "github.com/spf13/viper"

func InitConfig() {

	viper.AutomaticEnv()

	viper.SetEnvPrefix("BLOG")

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./Config")
	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			panic("配置文件未找到")
		} else {
			panic(err)
		}

	}

}

func GetConfig(key string) interface{} {
	if viper.IsSet(key) {
		return viper.Get(key)
	}
	panic("配置项未找到: " + key)
}
