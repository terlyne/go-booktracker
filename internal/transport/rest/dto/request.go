package dto

type CreateBookRequest struct {
	Title       string `json:"title" validate:"required"`
	PublishedAt string `json:"published_at" validate:"required"`
	PublisherID string `json:"publisher_id" validate:"required"`
}

type CreatePublisherRequest struct {
	OrgName string `json:"org_name" validate:"required"`
	Address string `json:"address" validate:"required"`
}
