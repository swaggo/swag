package structs

type FormModel struct {
	Foo string `form:"f" binding:"required" validate:"max=10"`
	// B is another field
	B bool
}

type AuthHeader struct {
	// Token is the auth token
	Token string `header:"X-Auth-Token" binding:"required"`
	// AnotherHeader is another header
	AnotherHeader int `validate:"gte=0,lte=10"`
}

type PathModel struct {
	// ID is the id
	Identifier int    `uri:"id" binding:"required"`
	Name       string `validate:"max=10"`
}

type Page struct {
	Limit  int      `query:"size" form:"count" binding:"required" minimum:"1"`
	Tags   []string `form:"tag" collectionFormat:"multi"`
	Hidden string   `query:"-"`
}

type Search struct {
	// Pagination settings.
	First  *Page `query:"page" form:"paging" binding:"required"`
	Second Page  `json:"more"`
	Skip   Page  `query:"-"`
	Term   string
}

type ExplicitQuery struct {
	First string `query:"page.size"`
	Page  Page
	Tag   bool `query:"page.tag"`
}

type NestedQuery struct {
	Filters ExplicitQuery
}
