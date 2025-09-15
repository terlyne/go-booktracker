package dto

type CreateBookRequest struct {
	Title       string `json:"title" validate:"required"`
	PublishedAt string `json:"published_at" validate:"required"`
	PublisherID string `json:"publisher_id" validate:"required"`
}
