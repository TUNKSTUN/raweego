package grpc

import (
	"context"
	"database/sql"
	"log"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	pb "github.com/raweego/backend/internal/gen"
	"github.com/raweego/backend/internal/gen/genconnect"
	"github.com/raweego/backend/internal/usecase"
)

type ReaderServer struct {
	genconnect.UnimplementedReaderServiceHandler
	db        *sql.DB
	processor *usecase.DocumentProcessor
	stateSvc  *usecase.ReadingStateService
}

func NewReaderServer(db *sql.DB, processor *usecase.DocumentProcessor, stateSvc *usecase.ReadingStateService) *ReaderServer {
	return &ReaderServer{
		db:        db,
		processor: processor,
		stateSvc:  stateSvc,
	}
}

func (s *ReaderServer) GetDocumentStructure(ctx context.Context, req *connect.Request[pb.DocumentRequest]) (*connect.Response[pb.DocumentStructure], error) {
	docID, err := uuid.Parse(req.Msg.DocumentId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}

	chapters, err := s.processor.ParsePDFStructure(ctx, docID, "")
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	var pbChapters []*pb.Chapter
	for _, ch := range chapters {
		var pbLines []*pb.Line
		for _, line := range ch.Lines {
			pbLines = append(pbLines, &pb.Line{
				Index:   int32(line.Index),
				Content: line.Content,
			})
		}
		pbChapters = append(pbChapters, &pb.Chapter{
			ChapterId: ch.ID,
			Title:     ch.Title,
			Lines:     pbLines,
		})
	}

	res := connect.NewResponse(&pb.DocumentStructure{
		DocumentId: req.Msg.DocumentId,
		Chapters:   pbChapters,
	})
	return res, nil
}

func (s *ReaderServer) StreamDocumentText(ctx context.Context, req *connect.Request[pb.StreamRequest], stream *connect.ServerStream[pb.TextLine]) error {
	log.Printf("Streaming text for doc %s starting at line %d", req.Msg.DocumentId, req.Msg.StartLineIndex)

	lines := []string{
		"This is the first streamed line from Connect RPC.",
		"The Connect stream is delivering text seamlessly.",
		"The React Native client will read this using local TTS.",
	}

	for i, text := range lines {
		err := stream.Send(&pb.TextLine{
			Index:       req.Msg.StartLineIndex + int32(i),
			Content:     text,
			RequiresTts: true,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *ReaderServer) SyncReadingState(ctx context.Context, req *connect.Request[pb.SyncStateRequest]) (*connect.Response[pb.SyncStateResponse], error) {
	err := s.stateSvc.UpdateState(ctx, req.Msg.UserId, req.Msg.DocumentId, req.Msg.CurrentChapterId, int(req.Msg.CurrentLineIndex))
	if err != nil {
		return connect.NewResponse(&pb.SyncStateResponse{Success: false, Message: err.Error()}), nil
	}
	return connect.NewResponse(&pb.SyncStateResponse{Success: true, Message: "State synced successfully"}), nil
}
