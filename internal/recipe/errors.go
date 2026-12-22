package recipe

import "errors"

var (
	ErrNotFound      = errors.New("receta no encontrada")
	ErrAlreadyExists = errors.New("ya existe una receta con ese nombre")
	ErrInvalidInput  = errors.New("datos inválidos")
	ErrInUse         = errors.New("la receta está en uso como sub-receta y no puede eliminarse")
	ErrSelfReference = errors.New("una receta no puede referenciarse a sí misma como sub-receta")
	ErrDependency    = errors.New("ingrediente o sub-receta referenciado no existe")
	ErrCycleDetected = errors.New("se detectó un ciclo en las sub-recetas")

)
