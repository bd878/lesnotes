package model

import "errors"

type ReorderRequest struct {
	ID       int64 `json:"id"`
	ParentID int64 `json:"parent"`
	NextID   int64 `json:"next"`
	PrevID   int64 `json:"prev"`
}

func (r ReorderRequest) Validate() error {
	if r.ID <= 0 {
		return errors.New("a positive message id is required")
	}

	if r.ParentID < -1 || r.ParentID == r.ID {
		return errors.New("invalid destination parent")
	}

	var siblingID int64
	switch {
	case r.NextID > 0 && r.PrevID == 0:
		siblingID = r.NextID
	case r.PrevID > 0 && r.NextID == 0:
		siblingID = r.PrevID
	default:
		return errors.New("provide exactly one positive sibling id in next or prev")
	}

	if siblingID == r.ID || siblingID == r.ParentID {
		return errors.New("the sibling must differ from the message and its parent")
	}

	return nil
}

type ReorderResponse struct {
	ID          int64  `json:"id"`
	Description string `json:"description"`
}
