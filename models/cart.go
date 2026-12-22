package models

// Cart is the session shopping cart, keyed by post ID.
type Cart map[string]CartItem

type CartItem struct {
	Post  Post `json:"post"`
	Count int  `json:"count"`
}
