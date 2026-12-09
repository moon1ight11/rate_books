package authorhandlers

import authorsservice "rate_books/internal/services/authors-service"

func (b AuthorRequest) ToInput() authorsservice.CreateAuthorInput {
	return authorsservice.CreateAuthorInput{
		FirstName: b.FirstName, LastName: b.LastName, MiddleName: b.MiddleName,
		BirthDate: b.BirthDate, Country: b.Country, Bio: b.Bio,
	}
}
