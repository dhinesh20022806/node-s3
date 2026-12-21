package replications

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	genpb "github.com/dhinesh20022806/grpc_service/proto/gen"
	"github.com/dhinesh20022806/node-s3/app/pkg/dbx"
	"github.com/dhinesh20022806/node-s3/app/pkg/queue"
	. "github.com/dhinesh20022806/node-s3/app/pkg/redis"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var conn *grpc.ClientConn

type Connections map[string]genpb.ObjectServiceClient

var clients Connections

func init() {
	var err error

	ctx := context.Background()

	items, err := Client.LRange(ctx, MY_DESTINATION, 0, -1).Result()

	if err != nil {
		slog.Info("failed to reading from redis", "error", err)
	}

	for _, destinationIP := range items {
		conn, err = grpc.NewClient(fmt.Sprintf("%s", destinationIP), grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			slog.Info(fmt.Sprintf("connection failed: to %s", destinationIP), "error", err)
			continue
		}
		clients[destinationIP] = genpb.NewObjectServiceClient(conn)
	}

}

func PushToNode() {

	q := queue.NewQueue[int64]()
	for {

		val, isExists := q.Enqueue()

		var rows []dbx.Replication
		var err error

		if isExists {
			rows, err = dbx.ReadReplicationLog(&dbx.Cursor{
				ID: val,
			})
		} else {
			rows, err = dbx.ReadReplicationLog(nil)
		}

		if err != nil {
			slog.Info("can't read replication logs from database", "error", err)
		}

		if len(rows) > 0 {
			q.Push(rows[len(rows)-1].ID)
		}

		if q.IsEmpty() {
			break
		}

		for _, row := range rows {

			object, err := dbx.Select(row.ObjectID)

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

			ctx := context.Background()

			_, err = clients[row.DestinationIP].StoreObject(ctx, &genpb.StoreObjectRequest{
				ObjectId: row.ObjectID,
				Data:     buffer,
			})

			if err != nil {
				slog.Info("failed: push replication to other node", "replicationID", row.ID, "destinationIP", row.DestinationIP)
				continue
			}

			slog.Info("push replication to other node", "replicationID", row.ID, "destinationIP", row.DestinationIP)
			if err = dbx.CompleteStatusReplication(row.ID); err != nil {
				slog.Info("replication status didn't update to complete", "err", err)
			} else {
				slog.Info("replication status update to completed", "replicationID", row.ID, "destinationIP", row.DestinationIP)
			}
		}

	}
}
