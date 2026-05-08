package models

// Product represents a menu item
type Product struct {
	ID          int     `json:"id_producto" db:"id_producto"`
	Nombre      string  `json:"nombre" db:"nombre"`
	Precio      float64 `json:"precio" db:"precio"`
	IDCategoria int     `json:"id_categoria" db:"id_categoria"`
}

// Category represents a product category
type Category struct {
	ID          int    `json:"id_categoria" db:"id_categoria"`
	Nombre      string `json:"nombre" db:"nombre"`
	Descripcion string `json:"descripcion,omitempty" db:"descripcion"`
}

// SubCategory represents a product subcategory
type SubCategory struct {
	ID          int    `json:"id_subcategoria" db:"id_subcategoria"`
	Nombre      string `json:"nombre" db:"nombre"`
	IDCategoria int    `json:"id_categoria" db:"id_categoria"`
}
