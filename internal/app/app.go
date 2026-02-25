package app

import (
	"fmt"
	"log/slog"
	"net"
	"pingpong/grpcserver"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type App struct {
	log  *slog.Logger
	grpc *grpc.Server
	port int
}

func New(log *slog.Logger, port int) *App {
	grpcServer := grpc.NewServer()
	grpcserver.Register(grpcServer)
	reflection.Register(grpcServer)
	return &App{
		log:  log,
		grpc: grpcServer,
		port: port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpc.Run"
	log := a.log.With("op", op)
	log.Info("starting grpc server")

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	log.Info("grpc server ia running on %s", l.Addr().String())

	if err = a.grpc.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) Stop() {
	const op = "grpc.Stop"
	log := a.log.With("op", op)
	log.Info("stopping grpc server")
	a.grpc.GracefulStop()
}
