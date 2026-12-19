package biz

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/yylego/kratos-ebz/ebzkratos"
	pb "github.com/yylego/kratos-examples/demo2kratos/api/article"
	"github.com/yylego/kratos-examples/demo2kratos/internal/data"
	"github.com/yylego/must"
	"go.einride.tech/aip/ordering"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Article is the GORM type mapped to the "articles" table. This service owns
// the table; demo1kratos keeps a duplicate of it just to cascade-delete a
// student's articles (the two services share one database).
//
// Article 是映射到 articles 表的 GORM 模型，当前服务是这张表的归属方；
// demo1kratos 里有一份镜像，仅用于删学生时顺带删文章（两服务共用一个库）
type Article struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Title     string `gorm:"size:256;not null"`
	Content   string `gorm:"type:text"`
	StudentID int64  `gorm:"index"`
}

func (Article) TableName() string { return "articles" }

type ArticleUsecase struct {
	data *data.Data
	slog *slog.Logger
}

func NewArticleUsecase(data *data.Data, logger *slog.Logger) (*ArticleUsecase, error) {
	// Migrate the owned table plus the mirrored students table (needed in the
	// existence check); both services share one database
	// 建好本服务拥有的 articles 表，外加镜像的 students 表（供存在性校验用）
	if err := data.Migrate(&Article{}, &Student{}); err != nil {
		return nil, err
	}
	return &ArticleUsecase{
		data: data,
		slog: logger,
	}, nil
}

func (uc *ArticleUsecase) CreateArticle(ctx context.Context, a *Article) (*Article, *ebzkratos.Ebz) {
	must.Nice(a.Title)
	must.True(a.StudentID > 0)

	// Lock the student row and insert the article in one transaction: the FOR
	// SHARE lock blocks a concurrent DeleteStudent (which takes FOR UPDATE) from
	// removing this student before we commit, so we cannot end up with an article
	// pointing at a student that's being deleted.
	// 在一个事务里锁住学生行再插入文章：FOR SHARE 锁会挡住并发的 DeleteStudent
	// （它持 FOR UPDATE）在本事务提交前删除该学生，从而绝不会创建出指向
	// "正在被删除的学生"的文章
	res := &Article{
		Title:     a.Title,
		Content:   a.Content,
		StudentID: a.StudentID,
	}
	err := uc.data.DB().WithContext(ctx).Transaction(func(db *gorm.DB) error {
		var student Student
		if err := db.Clauses(clause.Locking{
			Strength: clause.LockingStrengthShare,
		}).First(&student, a.StudentID).Error; err != nil {
			return err
		}
		return db.Create(res).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ebzkratos.New(pb.ErrorBadParam("student %d does not exist", a.StudentID))
		}
		return nil, ebzkratos.New(pb.ErrorArticleCreateFailure("create article: %v", err))
	}
	uc.slog.InfoContext(
		ctx,
		"created article",
		"id",
		res.ID,
		"student_id",
		res.StudentID,
	)
	return res, nil
}

func (uc *ArticleUsecase) UpdateArticle(ctx context.Context, a *Article, fields []string) (*Article, *ebzkratos.Ebz) {
	must.True(a.ID > 0)
	must.True(len(fields) > 0)
	if slices.Contains(fields, "title") {
		must.Nice(a.Title)
	}

	// Same transaction + FOR SHARE lock as CreateArticle: the (new) owning
	// student cannot be deleted while we re-point the article.
	// 与 CreateArticle 相同的事务 + FOR SHARE 锁：改文章归属期间，新归属的学生不会被并发删除
	res := &Article{
		ID: a.ID,
	}
	var studentMissing, articleMissing bool
	err := uc.data.DB().WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if slices.Contains(fields, "student_id") {
			must.True(a.StudentID > 0)
			var student Student
			if err := db.Clauses(clause.Locking{
				Strength: clause.LockingStrengthShare,
			}).First(&student, a.StudentID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					studentMissing = true
					return nil
				}
				return err
			}
		}
		upd := db.Model(res).Select(fields).Updates(a)
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			articleMissing = true
			return nil
		}
		return db.First(res, a.ID).Error
	})
	if err != nil {
		return nil, ebzkratos.New(pb.ErrorDbError("update article: %v", err))
	}
	if studentMissing {
		return nil, ebzkratos.New(pb.ErrorBadParam("student %d does not exist", a.StudentID))
	}
	if articleMissing {
		return nil, ebzkratos.New(pb.ErrorArticleNotFound("article %d not found", a.ID))
	}
	return res, nil
}

func (uc *ArticleUsecase) DeleteArticle(ctx context.Context, id int64) *ebzkratos.Ebz {
	must.True(id > 0)

	del := uc.data.DB().WithContext(ctx).Delete(&Article{}, id)
	if del.Error != nil {
		return ebzkratos.New(pb.ErrorDbError("delete article: %v", del.Error))
	}
	if del.RowsAffected == 0 {
		return ebzkratos.New(pb.ErrorArticleNotFound("article %d not found", id))
	}
	uc.slog.InfoContext(ctx, "deleted article", "id", id)
	return nil
}

func (uc *ArticleUsecase) GetArticle(ctx context.Context, id int64) (*Article, *ebzkratos.Ebz) {
	must.True(id > 0)

	res := &Article{}
	if err := uc.data.DB().WithContext(ctx).First(res, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ebzkratos.New(pb.ErrorArticleNotFound("article %d not found", id))
		}
		return nil, ebzkratos.New(pb.ErrorDbError("get article: %v", err))
	}
	return res, nil
}

type ArticleList struct {
	Page      int32
	PageSize  int32
	Sort      string
	Title     string
	StudentID int64
}

func (uc *ArticleUsecase) ListArticles(ctx context.Context, opts ArticleList) ([]*Article, int32, *ebzkratos.Ebz) {
	must.True(opts.Page >= 1)
	must.True(opts.PageSize >= 1)

	var sortSpec ordering.OrderBy
	if err := sortSpec.UnmarshalString(opts.Sort); err != nil {
		return nil, 0, ebzkratos.New(pb.ErrorBadParam("sort: %v", err))
	}
	if err := sortSpec.ValidateForPaths("id", "title", "student_id"); err != nil {
		return nil, 0, ebzkratos.New(pb.ErrorBadParam("sort: %v", err))
	}
	db := uc.data.DB().WithContext(ctx).Model(&Article{})
	if opts.StudentID != 0 {
		db = db.Where("student_id = ?", opts.StudentID)
	}
	if opts.Title != "" {
		db = db.Where("title = ?", opts.Title)
	}
	var count int64
	if err := db.Session(&gorm.Session{}).Count(&count).Error; err != nil {
		return nil, 0, ebzkratos.New(pb.ErrorDbError("count articles: %v", err))
	}

	// Use id to break ties across pages.
	// 排序值相同时按 id 排列，确保分页顺序稳定。
	if !slices.ContainsFunc(sortSpec.Fields, func(f ordering.Field) bool { return f.Path == "id" }) {
		sortSpec.Fields = append(sortSpec.Fields, ordering.Field{
			Path: "id",
		})
	}
	for _, field := range sortSpec.Fields {
		db = db.Order(clause.OrderByColumn{
			Column: clause.Column{
				Name: field.Path,
			},
			Desc: field.Desc,
		})
	}
	offset := (int(opts.Page) - 1) * int(opts.PageSize)
	var items []*Article
	if err := db.Offset(offset).Limit(int(opts.PageSize)).Find(&items).Error; err != nil {
		return nil, 0, ebzkratos.New(pb.ErrorDbError("list articles: %v", err))
	}
	return items, int32(count), nil
}
