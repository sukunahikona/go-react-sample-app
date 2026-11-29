package book

import (
	"github.com/google/wire"

	"go-react-sample-app/book/controller"
	"go-react-sample-app/book/repository"
	"go-react-sample-app/book/service"
)

var ProviderSet = wire.NewSet(
	repository.NewBookRepository,
	service.NewBookService,
	controller.NewBookController,
)
