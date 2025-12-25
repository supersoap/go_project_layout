package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Environment string      `mapstructure:"environment"`
	Port        string      `mapstructure:"port"`
	DBConfig    DBConfig    `mapstructure:"db"`
	KafkaConfig KafkaConfig `mapstructure:"kafka"`
}

type DBConfig struct {
	Host         string `mapstructure:"host"`
	Port         string `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"db_name"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

type KafkaConfig struct {
	Brokers            []string `mapstructure:"brokers"`
	ConsumerGroup      string   `mapstructure:"consumer_group"`
	ProducerAcks       int      `mapstructure:"producer_acks"` // 0, 1, -1 (all)
	ProducerRetries    int      `mapstructure:"producer_retries"`
	ConsumerAutoCommit bool     `mapstructure:"consumer_auto_commit"`
	ConsumerOffset     string   `mapstructure:"consumer_offset"` // earliest, latest
	Topics             Topics   `mapstructure:"topics"`
}

type Topics struct {
	AlbumCreated string `mapstructure:"album_created"`
}

// getEnvironment returns the application environment, defaulting to "local"
func getEnvironment() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		return "local"
	}
	return env
}

func setupViperPaths() {
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("/etc/app")
}

func loadConfigFile(env string) error {
	viper.SetConfigName("config." + env)
	err := viper.ReadInConfig()
	if err != nil {
		viper.SetConfigName("config.local")
		err = viper.ReadInConfig()
		if err != nil {
			return err
		}
	}
	return nil
}

func setupEnvBindings() {
	viper.AutomaticEnv()
	viper.SetEnvPrefix("APP")

	viper.BindEnv("port", "APP_PORT")
	viper.BindEnv("db.host", "APP_DB_HOST")
	viper.BindEnv("db.port", "APP_DB_PORT")
	viper.BindEnv("db.user", "APP_DB_USER")
	viper.BindEnv("db.password", "APP_DB_PASSWORD")
	viper.BindEnv("db.db_name", "APP_DB_NAME")
	viper.BindEnv("db.max_idle_conns", "APP_DB_MAX_IDLE_CONNS")
	viper.BindEnv("db.max_open_conns", "APP_DB_MAX_OPEN_CONNS")

	// Kafka environment bindings
	viper.BindEnv("kafka.brokers", "APP_KAFKA_BROKERS")
	viper.BindEnv("kafka.consumer_group", "APP_KAFKA_CONSUMER_GROUP")
	viper.BindEnv("kafka.producer_acks", "APP_KAFKA_PRODUCER_ACKS")
	viper.BindEnv("kafka.producer_retries", "APP_KAFKA_PRODUCER_RETRIES")
	viper.BindEnv("kafka.consumer_auto_commit", "APP_KAFKA_CONSUMER_AUTO_COMMIT")
	viper.BindEnv("kafka.consumer_offset", "APP_KAFKA_CONSUMER_OFFSET")
	viper.BindEnv("kafka.topics.album_created", "APP_KAFKA_TOPIC_ALBUM_CREATED")
}

func unmarshalConfig(env string) (*Config, error) {
	var config Config
	err := viper.Unmarshal(&config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func LoadConfig() (*Config, error) {
	env := getEnvironment()

	setupViperPaths()

	if err := loadConfigFile(env); err != nil {
		return nil, err
	}

	setupEnvBindings()

	return unmarshalConfig(env)
}
