package validator

import "regexp"

func IsValidBrazilianZipcode(zipcode string) bool {
	match, _ := regexp.MatchString(`^\d{8}$`, zipcode)
	return match
}

