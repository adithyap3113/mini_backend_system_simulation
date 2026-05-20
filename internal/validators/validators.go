package validators

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validate is the shared validator instance with custom rules registered.
var Validate *validator.Validate

// Init sets up the validator with custom validation tags.
func Init() {
	Validate = validator.New()
	_ = Validate.RegisterValidation("valid_url", validateURLTag)
}

// validateURLTag is a custom validator tag for URL fields.
func validateURLTag(fl validator.FieldLevel) bool {
	return ValidateSingleURL(fl.Field().String()) == nil
}

// ValidateSingleURL checks that a URL string is valid http(s) and within length limits.
func ValidateSingleURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return fmt.Errorf("URL must not be empty")
	}
	if len(rawURL) > 2048 {
		return fmt.Errorf("URL exceeds maximum length of 2048 characters")
	}
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %s", rawURL)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL must use http or https scheme, got: %s", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL must have a valid host: %s", rawURL)
	}
	return nil
}

// ValidateURLSlice checks a slice of URLs for validity and array-size limits.
func ValidateURLSlice(urls []string, fieldName string) error {
	if len(urls) > 20 {
		return fmt.Errorf("%s: maximum 20 URLs per array allowed, got %d", fieldName, len(urls))
	}
	for i, u := range urls {
		if err := ValidateSingleURL(u); err != nil {
			return fmt.Errorf("%s[%d]: %w", fieldName, i, err)
		}
	}
	return nil
}

// ValidateCreateProduct performs full validation on a create-product request.
func ValidateCreateProduct(name, sku string, imageURLs, videoURLs []string) error {
	name = strings.TrimSpace(name)
	sku = strings.TrimSpace(sku)
	if name == "" {
		return fmt.Errorf("name is required and must not be empty")
	}
	if sku == "" {
		return fmt.Errorf("sku is required and must not be empty")
	}
	if err := ValidateURLSlice(imageURLs, "image_urls"); err != nil {
		return err
	}
	if err := ValidateURLSlice(videoURLs, "video_urls"); err != nil {
		return err
	}
	return nil
}

// ValidateAddMedia validates the add-media request ensuring at least one array is provided.
func ValidateAddMedia(imageURLs, videoURLs []string) error {
	if len(imageURLs) == 0 && len(videoURLs) == 0 {
		return fmt.Errorf("at least one of image_urls or video_urls must be provided")
	}
	if err := ValidateURLSlice(imageURLs, "image_urls"); err != nil {
		return err
	}
	if err := ValidateURLSlice(videoURLs, "video_urls"); err != nil {
		return err
	}
	return nil
}

// FormatValidationErrors converts validator.ValidationErrors into a readable string.
func FormatValidationErrors(err error) string {
	if ve, ok := err.(validator.ValidationErrors); ok {
		var msgs []string
		for _, fe := range ve {
			msgs = append(msgs, fmt.Sprintf("field '%s' failed on '%s' validation", fe.Field(), fe.Tag()))
		}
		return strings.Join(msgs, "; ")
	}
	return err.Error()
}
