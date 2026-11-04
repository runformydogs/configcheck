package api

import (
	"context"
	"errors"
	"net"

	"github.com/runformydogs/configcheck/internal/api/proto"
	"github.com/runformydogs/configcheck/internal/audit"
	"github.com/runformydogs/configcheck/internal/parser"
	"google.golang.org/grpc"
)

type grpcServer struct {
	srv  *grpc.Server
	deps Deps
	lis  net.Listener
}

type grpcHandler struct {
	pb.UnimplementedAuditServiceServer
	deps Deps
}

func NewGRPC(deps Deps, addr string) (Server, error) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := grpc.NewServer()
	pb.RegisterAuditServiceServer(s, &grpcHandler{deps: deps})

	return &grpcServer{
		srv:  s,
		deps: deps,
		lis:  lis,
	}, nil
}

func (s *grpcServer) Name() string { return "gRPC" }

func (s *grpcServer) Start() error {
	s.deps.Logger.Info("starting server", "name", s.Name(), "addr", s.lis.Addr().String())
	return s.srv.Serve(s.lis)
}

func (s *grpcServer) Stop(ctx context.Context) error {
	s.deps.Logger.Info("stopping server", "name", s.Name())
	s.srv.GracefulStop()
	return nil
}

func (h *grpcHandler) Check(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	findings, err := audit.Check(req.Config, h.deps.Rules)
	if err != nil {
		if errors.Is(err, parser.ErrInvalidInput) {
			h.deps.Logger.Warn("invalid config format received via gRPC", "err", err)
			return &pb.CheckResponse{Error: err.Error()}, nil
		}
		h.deps.Logger.Error("audit check failed via gRPC", "err", err)
		return nil, err
	}

	var pbFindings []*pb.Finding
	for _, f := range findings {
		pbFindings = append(pbFindings, &pb.Finding{
			RuleId:         f.RuleID,
			KeyPath:        f.KeyPath,
			Severity:       f.Severity.String(),
			Message:        f.Message,
			Recommendation: f.Recommendation,
		})
	}

	h.deps.Logger.Info("config checked successfully via gRPC", "findings_count", len(findings))
	return &pb.CheckResponse{
		Findings: pbFindings,
		Count:    int32(len(pbFindings)),
	}, nil
}
