package model

import "errors"

var ErrUserAlreadyExists = errors.New("user already exists")
var ErrBinaryRequiresStream = errors.New("binary record requires streaming via GetRecordStream")
