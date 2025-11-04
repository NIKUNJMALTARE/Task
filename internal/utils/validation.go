package utils

import (
    "fmt"
    "strings"

    "github.com/go-playground/validator/v10"
)

func ValidationErrorToString(err error) string {
    if err == nil {
        return ""
    }
    var sb strings.Builder
    if errs, ok := err.(validator.ValidationErrors); ok {
        for _, e := range errs {
            sb.WriteString(fmt.Sprintf("Field '%s' failed on the '%s' rule; ", e.Field(), e.Tag()))
        }
        return sb.String()
    }
    return err.Error()
}
