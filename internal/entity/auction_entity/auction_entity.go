package auction_entity

import (
	"context"
	"fullcycle-auction-go/internal/internal_error"
	"time"

	"github.com/google/uuid"
)

func CreateAuction(
	productName, category, description string,
	condition ProductCondition,
) (*Acution, *internal_error.InternalError) {

	auction := &Acution{
		Id:          uuid.New().String(),
		ProductName: productName,
		Category:    category,
		Description: description,
		Condition:   condition,
		Status:      Active,
		Timestamp:   time.Now(),
	}

	if err := auction.Validate(); err != nil {
		return nil, err
	}

	return auction, nil
}

func (au *Acution) Validate() *internal_error.InternalError {
	if len(au.ProductName) <= 1 {
		return internal_error.NewBadRequestError("invalid auction: product name must have more than 1 character")
	}
	if len(au.Category) <= 2 {
		return internal_error.NewBadRequestError("invalid auction: category must have more than 2 characters")
	}
	if len(au.Description) <= 10 {
		return internal_error.NewBadRequestError("invalid auction: description must have more than 10 characters")
	}
	if au.Condition < New || au.Condition > Refurbished {
		return internal_error.NewBadRequestError("invalid auction: unknown product condition")
	}
	if au.Status != Active && au.Status != Completed {
		return internal_error.NewBadRequestError("invalid auction: unknown status")
	}
	return nil
}

type Acution struct {
	Id          string
	ProductName string
	Category    string
	Description string
	Condition   ProductCondition
	Status      AcutionStatus
	Timestamp   time.Time
}

type ProductCondition int
type AcutionStatus int

const (
	Active AcutionStatus = iota
	Completed
)

const (
	New ProductCondition = iota
	Used
	Refurbished
)

type AuctionRepositoryInterface interface {
	CreateAuction(ctx context.Context, auctionEntity Acution) *internal_error.InternalError
	FindAuctionById(
		ctx context.Context, id string) (*Acution, *internal_error.InternalError)
	FindAuction(
		ctx context.Context,
		status AcutionStatus,
		category, productName string) ([]Acution, *internal_error.InternalError)
}
