package request

type ContentCreateInput struct {
	Title  string
	Genre  string
	Review string
	Notes  string
	Tag    string
	Score  int
}

type ContentUpdateInput struct {
	ID     string
	Title  string
	Genre  string
	Review string
	Notes  string
	Tag    string
	Score  int
}
