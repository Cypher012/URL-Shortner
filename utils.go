package main

import (
	"fmt"
	"os"
)

const charset = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func ToBase62(num int64) string {
	if num == 0 {
		return string(charset[0])
	}

	result := ""
	for num > 0 {
		result = string(charset[num%62]) + result
		num /= 62
	}
	return result

}

func BuildUrl(shortcode string) string {
	shortURL := fmt.Sprintf("%s/%s", os.Getenv("BASE_URL"), shortcode)
	return shortURL
}
