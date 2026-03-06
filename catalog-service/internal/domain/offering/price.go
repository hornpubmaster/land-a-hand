package offering

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Price struct {
	whole uint32
	//cents, pennies, etc...
	kopeks uint8
	//todo: currencyId
}

var (
	ErrTooManyKopeks        = errors.New("too many kopeks")
	ErrIncorrectPriceFormat = errors.New("incorrect price format")
)

func NewPrice(whole uint32, kopeks uint8) (Price, error) {
	if err := validatePrice(whole, kopeks); err != nil {
		return Price{}, err
	}
	return Price{whole, kopeks}, nil
}

func validatePrice(whole uint32, kopeks uint8) error {
	if kopeks >= 100 {
		return ErrTooManyKopeks
	}
	return nil
}

func ParsePrice(price string) (Price, error) {
	priceParts := strings.Split(price, ".")
	if len(priceParts) != 2 {
		return Price{}, ErrIncorrectPriceFormat
	}
	whole, err := strconv.ParseUint(priceParts[0], 10, 32)
	if err != nil {
		return Price{}, ErrIncorrectPriceFormat
	}
	kopeks, err := strconv.ParseUint(priceParts[1], 10, 8)
	if err != nil {
		return Price{}, ErrIncorrectPriceFormat
	}
	return Price{
		whole:  uint32(whole),
		kopeks: uint8(kopeks),
	}, nil
}

func (p Price) Whole() uint32 {
	return p.whole
}

func (p Price) Kopeks() uint8 {
	return p.kopeks
}

func (p Price) String() string {
	return fmt.Sprintf("%d.%02d", p.whole, p.kopeks)
}
