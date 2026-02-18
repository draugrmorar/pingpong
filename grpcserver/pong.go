package grpcserver

import (
	"context"
	"strings"

	ppv1 "github.com/draugrmorar/ping_pong_proto/gen/go/pingpong"
	"google.golang.org/grpc"
)

type serverAPI struct {
	ppv1.UnimplementedPingServer
}

func Register(grpc *grpc.Server) {
	ppv1.RegisterPingServer(grpc, &serverAPI{})
}

func (s *serverAPI) Ping(ctx context.Context, req *ppv1.PingRequest) (*ppv1.PongResponse, error) {
	if strings.ToLower(req.GetPing()) == "ping" {
		return &ppv1.PongResponse{
			Pong: "pong",
		}, nil
	}
	return &ppv1.PongResponse{
		Pong: "",
	}, nil
}
