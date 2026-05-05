package repository

import "room-booking/internal/domain"

type PaginatedBookings struct {
	Items    []*domain.Booking
	Total    int
	Page     int
	PageSize int
}

func (p *PaginatedBookings) TotalPages() int {
	if p.PageSize == 0 {
		return 0
	}
	return (p.Total + p.PageSize - 1) / p.PageSize
}

func (p *PaginatedBookings) HasNext() bool {
	return p.Page < p.TotalPages()
}

func (p *PaginatedBookings) HasPrev() bool {
	return p.Page > 1
}
