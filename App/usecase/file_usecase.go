package usecase

import "simpleged/model"

type FileUsecase struct {
}

func NewFileUsecase() FileUsecase {
	return FileUsecase{}
}

func (pu *FileUsecase) GetFiles() ([]model.File, error) {
	return []model.File{}, nil
}
