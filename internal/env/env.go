package env

import (
	"log"
	"os"
	"strconv"
)

func GetEnvString(key,defaultValue string) string {
	if value,exists := os.LookupEnv(key); exists{
		return value
	}
	return defaultValue
}

func GetEnvInt(key string,defaultValue int) int {
	if value,exists := os.LookupEnv(key); exists{
		intValue , err :=strconv.Atoi(value)
		if err != nil{
			log.Print(err)
			return defaultValue
		}
		return intValue
	}
	return defaultValue
}
