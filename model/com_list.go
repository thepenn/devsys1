package model

import (
	"strconv"

	"github.com/emicklei/go-restful/v3"
)

const maxPageSize = 50

type ListOptions struct {
	All     bool
	Page    int
	PerPage int
	Keyword string
}

func GetListOptions(request *restful.Request) *ListOptions {
	pageStr := request.QueryParameter("page")
	perPageStr := request.QueryParameter("per_page")
	keyword := request.QueryParameter("keyword")
	page, err := strconv.Atoi(pageStr)
	if page < 1 || err != nil {
		page = 1
	}
	perPage, err := strconv.Atoi(perPageStr)
	if perPage < 1 || err != nil || perPage > maxPageSize {
		perPage = maxPageSize
	}
	return &ListOptions{
		All:     false,
		Page:    page,
		PerPage: perPage,
		Keyword: keyword,
	}
}
