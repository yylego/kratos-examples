package service

import (
	"context"
	"errors"
	"io"
	"slices"

	pb "github.com/yylego/kratos-examples/demo1kratos/api/student"
	"github.com/yylego/kratos-examples/demo1kratos/internal/biz"
)

type StudentService struct {
	pb.UnimplementedStudentServiceServer

	uc *biz.StudentUsecase
}

func NewStudentService(uc *biz.StudentUsecase) *StudentService {
	return &StudentService{
		uc: uc,
	}
}

func (s *StudentService) CreateStudent(ctx context.Context, req *pb.CreateStudentRequest) (*pb.CreateStudentReply, error) {
	if req.Name == "" {
		return nil, pb.ErrorBadParam("NAME IS REQUIRED")
	}
	v, ebz := s.uc.CreateStudent(ctx, &biz.Student{
		Name:      req.Name,
		Age:       req.Age,
		ClassName: req.ClassName,
	})
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.CreateStudentReply{
		Student: &pb.StudentInfo{
			Id:        v.ID,
			Name:      v.Name,
			Age:       v.Age,
			ClassName: v.ClassName,
		},
	}, nil
}

func (s *StudentService) UpdateStudent(ctx context.Context, req *pb.UpdateStudentRequest) (*pb.UpdateStudentReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	fields := []string{"name", "age", "class_name"}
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
	if slices.Contains(fields, "name") && req.Name == "" {
		return nil, pb.ErrorBadParam("NAME IS REQUIRED")
	}
	v, ebz := s.uc.UpdateStudent(ctx, &biz.Student{
		ID:        req.Id,
		Name:      req.Name,
		Age:       req.Age,
		ClassName: req.ClassName,
	}, fields)
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.UpdateStudentReply{
		Student: &pb.StudentInfo{
			Id:        v.ID,
			Name:      v.Name,
			Age:       v.Age,
			ClassName: v.ClassName,
		},
	}, nil
}

func (s *StudentService) DeleteStudent(ctx context.Context, req *pb.DeleteStudentRequest) (*pb.DeleteStudentReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	if ebz := s.uc.DeleteStudent(ctx, req.Id); ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.DeleteStudentReply{
		Success: true,
	}, nil
}

func (s *StudentService) GetStudent(ctx context.Context, req *pb.GetStudentRequest) (*pb.GetStudentReply, error) {
	if req.Id <= 0 {
		return nil, pb.ErrorBadParam("ID IS REQUIRED")
	}
	v, ebz := s.uc.GetStudent(ctx, req.Id)
	if ebz != nil {
		return nil, ebz.Erk
	}
	return &pb.GetStudentReply{
		Student: &pb.StudentInfo{
			Id:        v.ID,
			Name:      v.Name,
			Age:       v.Age,
			ClassName: v.ClassName,
		},
	}, nil
}

func (s *StudentService) ListStudents(ctx context.Context, req *pb.ListStudentsRequest) (*pb.ListStudentsReply, error) {
	if req.Page < 1 {
		return nil, pb.ErrorBadParam("PAGE MUST BE POSITIVE")
	}
	if req.PageSize < 1 {
		return nil, pb.ErrorBadParam("PAGE_SIZE MUST BE POSITIVE")
	}
	students, count, ebz := s.uc.ListStudents(ctx, biz.StudentList{
		Page:      req.Page,
		PageSize:  req.PageSize,
		Sort:      req.Sort,
		ClassName: req.ClassName,
	})
	if ebz != nil {
		return nil, ebz.Erk
	}
	items := make([]*pb.StudentInfo, 0, len(students))
	for _, v := range students {
		items = append(items, &pb.StudentInfo{
			Id:        v.ID,
			Name:      v.Name,
			Age:       v.Age,
			ClassName: v.ClassName,
		})
	}
	return &pb.ListStudentsReply{
		Students: items,
		Count:    count,
	}, nil
}

// StreamStudents sends one page in the same sequence as ListStudents.
// StreamStudents 按列表接口的顺序逐条发送一页数据。
func (s *StudentService) StreamStudents(req *pb.ListStudentsRequest, stream pb.StudentService_StreamStudentsServer) error {
	page, err := s.ListStudents(stream.Context(), req)
	if err != nil {
		return err
	}
	for _, item := range page.Students {
		if err := stream.Send(item); err != nil {
			return err
		}
	}
	return nil
}

// SyncStudents stops on the first failure. Changes that have committed remain in effect.
// SyncStudents 遇到错误即结束，已经提交的变更继续生效。
func (s *StudentService) SyncStudents(stream pb.StudentService_SyncStudentsServer) error {
	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		reply, err := s.syncStudent(stream.Context(), req)
		if err != nil {
			return err
		}
		if err := stream.Send(reply); err != nil {
			return err
		}
	}
}

func (s *StudentService) syncStudent(ctx context.Context, req *pb.SyncStudentRequest) (*pb.SyncStudentReply, error) {
	reply := &pb.SyncStudentReply{}
	switch change := req.Change.(type) {
	case *pb.SyncStudentRequest_Create:
		res, err := s.CreateStudent(ctx, change.Create)
		if err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncStudentReply_Created{
			Created: res.Student,
		}
	case *pb.SyncStudentRequest_Update:
		res, err := s.UpdateStudent(ctx, change.Update)
		if err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncStudentReply_Updated{
			Updated: res.Student,
		}
	case *pb.SyncStudentRequest_Delete:
		if _, err := s.DeleteStudent(ctx, change.Delete); err != nil {
			return nil, err
		}
		reply.Result = &pb.SyncStudentReply_DeletedId{
			DeletedId: change.Delete.Id,
		}
	default:
		return nil, pb.ErrorBadParam("expected create, update or delete")
	}
	return reply, nil
}
