package utils

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	. "github.com/dhinesh20022806/node-s3/app/pkg/redis"
	"github.com/redis/go-redis/v9"
)

// assume some compoent that never fail, is worst mistake
func WhatisMyIP() string {

	ctx := context.Background()

	val, err := Client.Get(ctx, MY_IP).Result()

	if err != nil && errors.Is(err, redis.Nil) {

		client := &http.Client{Timeout: 5 * time.Second}

		resp, err := client.Get("https://api.ipify.org?format=text")
		if err != nil {
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
		}

		val = strings.TrimSpace(string(body))

		err = Client.Set(ctx, MY_IP, val, 24*time.Hour).Err()
		if err != nil {
			slog.Info("failed to store in redis", "error", err)
		}
		return val
	} else {
		slog.Info("failed to fetch public ip from internet", "error", err)
	}

	return val

}
