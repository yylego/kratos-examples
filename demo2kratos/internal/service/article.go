package service

import (
	"context"
	"errors"
	"io"
	"slices"

	pb "github.com/yylego/kratos-examples/demo2kratos/api/article"
	"github.com/yylego/kratos-examples/demo2kratos/internal/biz"
)

type ArticleService struct {
	pb.UnimplementedArticleServiceServer

	uc *biz.ArticleUsecase
}

func NewArticleService(uc *biz.ArticleUsecase) *ArticleService {
	return &ArticleService{
		uc: uc,
	}
}

func (s *ArticleService) CreateArticle(ctx context.Context, req *pb.CreateArticleRequest) (*pb.CreateArticleReply, error) {
	if req.Title == "" {
		return nil, pb.ErrorBadParam("TITLE IS REQUIRED")
	}
	if req.StudentId <= 0 {
		return nil, pb.ErrorBadParam("STUDENT_ID IS REQUIRED")
	}
	v, ebz := s.uc.CreateArticle(ctx, &biz.Article{
		Title:     req.Title,
		Content:   req.Content,
		StudentID: req.StudentId,
	})
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.CreateArticleReply{
		Article: &pb.ArticleInfo{
			Id:        v.ID,
			Title:     v.Title,
			Content:   v.Content,
			StudentId: v.StudentID,
		},
	}, nil
}

func (s *ArticleService) UpdateArticle(ctx context.Context, req *pb.UpdateArticleRequest) (*pb.UpdateArticleReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	fields := []string{"title", "content", "student_id"}
	if req.UpdateMask != nil {
		if len(req.UpdateMask.Paths) == 0 {
			return nil, pb.ErrorBadParam("EMPTY UPDATE MASK")
		}
		for _, path := range req.UpdateMask.Paths {
			if !slices.Contains(fields, path) {
				return nil, pb.ErrorBadParam("cannot update field %q", path)
			}
		}
		fields = req.UpdateMask.Paths
	}
	if slices.Contains(fields, "title") && req.Title == "" {
		return nil, pb.ErrorBadParam("TITLE IS REQUIRED")
	}
	if slices.Contains(fields, "student_id") && req.StudentId <= 0 {
		return nil, pb.ErrorBadParam("STUDENT_ID IS REQUIRED")
	}
	v, ebz := s.uc.UpdateArticle(ctx, &biz.Article{
		ID:        req.Id,
		Title:     req.Title,
		Content:   req.Content,
		StudentID: req.StudentId,
	}, fields)
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.UpdateArticleReply{
		Article: &pb.ArticleInfo{
			Id:        v.ID,
			Title:     v.Title,
			Content:   v.Content,
			StudentId: v.StudentID,
		},
	}, nil
}

func (s *ArticleService) DeleteArticle(ctx context.Context, req *pb.DeleteArticleRequest) (*pb.DeleteArticleReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	if ebz := s.uc.DeleteArticle(ctx, req.Id); ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.DeleteArticleReply{
		Success: true,
	}, nil
}

func (s *ArticleService) GetArticle(ctx context.Context, req *pb.GetArticleRequest) (*pb.GetArticleReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	v, ebz := s.uc.GetArticle(ctx, req.Id)
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.GetArticleReply{
		Article: &pb.ArticleInfo{
			Id:        v.ID,
			Title:     v.Title,
			Content:   v.Content,
			StudentId: v.StudentID,
		},
	}, nil
}

func (s *ArticleService) ListArticles(ctx context.Context, req *pb.ListArticlesRequest) (*pb.ListArticlesReply, error) {
	return s.listArticles(ctx, biz.ArticleList{
		Page:     req.Page,
		PageSize: req.PageSize,
		Sort:     req.Sort,
		Title:    req.Title,
	})
}

// StreamArticles sends one page in the same sequence as ListArticles.
// StreamArticles 按列表接口的顺序逐条发送一页数据。
func (s *ArticleService) StreamArticles(req *pb.ListArticlesRequest, stream pb.ArticleService_StreamArticlesServer) error {
	page, err := s.ListArticles(stream.Context(), req)
	if err != nil {
		return err
	}
	for _, item := range page.Articles {
		if err := stream.Send(item); err != nil {
			return err
		}
	}
	return nil
}

// SyncArticles stops on the first failure. Changes that have committed remain in effect.
// SyncArticles 遇到错误即结束，已经提交的变更继续生效。
func (s *ArticleService) SyncArticles(stream pb.ArticleService_SyncArticlesServer) error {
	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		reply, err := s.syncArticle(stream.Context(), req)
		if err != nil {
			return err
		}
		if err := stream.Send(reply); err != nil {
			return err
		}
	}
}

func (s *ArticleService) syncArticle(ctx context.Context, req *pb.SyncArticleRequest) (*pb.SyncArticleReply, error) {
	reply := &pb.SyncArticleReply{}
	switch change := req.Change.(type) {
	case *pb.SyncArticleRequest_Create:
		res, err := s.CreateArticle(ctx, change.Create)
		if err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncArticleReply_Created{
			Created: res.Article,
		}
	case *pb.SyncArticleRequest_Update:
		res, err := s.UpdateArticle(ctx, change.Update)
		if err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncArticleReply_Updated{
			Updated: res.Article,
		}
	case *pb.SyncArticleRequest_Delete:
		if _, err := s.DeleteArticle(ctx, change.Delete); err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncArticleReply_DeletedId{
			DeletedId: change.Delete.Id,
		}
	default:
		return nil, pb.ErrorBadParam("expected create, update or delete")
	}
	return reply, nil
}

func (s *ArticleService) ListStudentArticles(ctx context.Context, req *pb.ListStudentArticlesRequest) (*pb.ListArticlesReply, error) {
	if req.StudentId <= 0 {
		return nil, pb.ErrorBadParam("STUDENT_ID IS REQUIRED")
	}
	return s.listArticles(ctx, biz.ArticleList{
		StudentID: req.StudentId,
		Page:      req.Page,
		PageSize:  req.PageSize,
		Sort:      req.Sort,
		Title:     req.Title,
	})
}

func (s *ArticleService) listArticles(ctx context.Context, opts biz.ArticleList) (*pb.ListArticlesReply, error) {
	if opts.Page < 1 {
		return nil, pb.ErrorBadParam("PAGE MUST BE POSITIVE")
	}
	if opts.PageSize < 1 {
		return nil, pb.ErrorBadParam("PAGE_SIZE MUST BE POSITIVE")
	}
	articles, count, ebz := s.uc.ListArticles(ctx, opts)
	if ebz != nil {
		return nil, ebz.Erk
	}
	items := make([]*pb.ArticleInfo, 0, len(articles))
	for _, v := range articles {
		items = append(items, &pb.ArticleInfo{
			Id:        v.ID,
			Title:     v.Title,
			Content:   v.Content,
			StudentId: v.StudentID,
		})
	}
	return &pb.ListArticlesReply{
		Articles: items,
		Count:    count,
	}, nil
}
