package responses

type CategoryResponse struct {
    ID   uint   `json:"id"`
    Slug string `json:"slug"`
    Name string `json:"name"`
}