package updater

import "errors"

var (
	ErrNoUpdateAvailable = errors.New("no hay una versión más nueva disponible")
	ErrUnsupportedAsset  = errors.New("el release no incluye un instalador compatible con este sistema")
	ErrChecksumMismatch  = errors.New("la verificación de integridad SHA-256 falló; descarga cancelada")
	ErrDownloadFailed    = errors.New("no se pudo descargar la actualización")
)
