package admin

import "errors"

var (
	ErrPasswordIncorrect  = errors.New("password incorrect")
	ErrUsernameExists     = errors.New("username already exists")
	ErrEmailExists        = errors.New("email already exists")
	ErrTemplateNotFound   = errors.New("agent template not found")
	ErrTemplateCodeExists = errors.New("agent template code already exists")
)
