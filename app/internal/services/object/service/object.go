// Package service provides storeobject and getobject which called from remote server
package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	. "github.com/dhinesh20022806/node-s3/app/pkg/redis"
	"github.com/dhinesh20022806/node-s3/app/utils"

	genpb "github.com/dhinesh20022806/grpc_service/proto/gen"
	"github.com/dhinesh20022806/node-s3/app/pkg/dbx"
	"github.com/dhinesh20022806/node-s3/app/pkg/dispatcher"
	"github.com/dhinesh20022806/node-s3/app/pkg/worker"
)

// Object type is empty struct for now.
type Object struct {
}

// NewObject create Object
func NewObject() *Object {
	return &Object{}
}

// StoreObject receiver which called from RPC, data pass to worker
func (o *Object) StoreObject(ctx context.Context, req *genpb.StoreObjectRequest) error {

	job := worker.WorkerJob{
		Data:   req.Data,
		Result: make(chan worker.WriteResult, 1),
	}

	dispatcher.DisPatcher.Submit(ctx, job)

	select {

	case result, ok := <-job.Result:

		if !ok {
			return errors.New("result channel closed without a value")
		}

		slog.Info("result arrived", "result filenName", result.Filename, "err", result.Err)
		if result.Err != nil {
			return errors.New("new error")
		}

		// save in sql

		err := dbx.InsertObject(result.Filename, result.Bytesize, result.StartAddr, req.ObjectId, 0)

		if err != nil {
			return err
		}

		ctx := context.Background()
		val, err := Client.Get(ctx, MY_DESIGNATION).Result()

		if val == "LEADER" {

			items, err := Client.LRange(ctx, MY_DESTINATION, 0, -1).Result()

			if err != nil {

			}
			publicIp := utils.WhatisMyIP()
			for _, item := range items {
				err = dbx.InsertReplication(req.ObjectId, publicIp, item, dbx.StatusPending)
				if err != nil {
					slog.Info("failed to insert replication", "object_id", req.ObjectId)
				}
			}
		}

		fmt.Printf("\nfile inserted\n")

		return nil

	case <-time.After(3 * time.Second):

		fmt.Println("Debugging Error: Channel timed out. No communication occurred.")
		return errors.New("Timeout")

	case <-ctx.Done():

		return errors.New("new error")

	}

}

// GetObject recevicer return bytes which is called from RPC
func (o *Object) GetObject(ctx context.Context, req *genpb.GetObjectRequest) ([]byte, error) {

	object, err := dbx.Select(req.ObjectId)

	if err != nil {

		fmt.Printf("error 77 = %v", err)

	}

	file, err := os.OpenFile(object.Filename, os.O_RDONLY, 0644)

	if err != nil {

		fmt.Printf("error 85 = %v", err)

	}

	buffer := make([]byte, object.ObjectSize)

	_, err = file.ReadAt(buffer, object.StartAddress)

	if err != nil {

		fmt.Printf("error 95 = %v", err)

	}

	return buffer, nil
}
