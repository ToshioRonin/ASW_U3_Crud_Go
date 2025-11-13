package model

type Proveedor struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	RFC       string `json:"rfc"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
}