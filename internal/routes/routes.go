package routes

import (
	"log"

	"github.com/OkaniYoshiii/blog-website/internal/config"
)

type Dependencies struct {
	Config config.Config
	Logger *log.Logger
}
