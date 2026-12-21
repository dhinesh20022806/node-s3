package redis

import (
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

const (
	MY_DESTINATION = "my_destination"
	MY_DESIGNATION = "my_designation"
	MY_IP          = "what_is_my_ip"
)

func init() {

	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	defer rdb.Close()

}

var Client = rdb
