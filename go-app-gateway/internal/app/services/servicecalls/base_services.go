package servicecalls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-app-gateway/internal/app/constants"
	"go-app-gateway/internal/dto"
	"go-app-gateway/internal/utils"

	"bitbucket.org/fastbanking/common-packages-go/httpclient"
	"bitbucket.org/fastbanking/common-packages-go/httpclient/models"
	"bitbucket.org/fastbanking/common-packages-go/logger"
	"bitbucket.org/fastbanking/common-packages-go/telemetry"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"gorm.io/datatypes"
)

type BaseServices struct {
}

func (s *BaseServices) buildHeaders(ctx context.Context, requestHeaders map[string]string) map[string]string {
	headers := map[string]string{
		constants.CONTENT_TYPE:      "application/json",
		constants.X_REQUEST_ID:      telemetry.GetTraceId(ctx),
		constants.TRACE_ID:          telemetry.GetTraceId(ctx),
		constants.X_TENANT:          string(utils.ExtractTenantTypeFromCtx(ctx)),
		constants.X_REFERRER:        viper.GetString("SERVICE_NAME"),
		constants.X_CLIENT_VERSION:  utils.ExtractClientVersionFromCtx(ctx),
		"Referer":                   viper.GetString("SERVICE_NAME"),
		constants.X_CLIENT_PLATFORM: utils.ExtractClientPlatformFromCtx(ctx),
		constants.X_CLIENT_APP:      utils.ExtractClientAppFromCtx(ctx),
	}

	// Merges requestHeaders into headers: headers keys will be replaced, new keys are added, and headers remain unchanged if requestHeaders is empty.
	for k, v := range requestHeaders {
		headers[k] = v
	}
	return headers
}

func (s *BaseServices) GET(ctx context.Context, apiUrl string, headers map[string]string, serviceName string, methodName string, loggingEnabled ...bool) (*datatypes.JSON, error) {
	var logEnabled bool = true

	var serviceCallResp dto.ServiceCallResponse

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	// Send a GET request
	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request "+serviceName+" "+methodName, request)
	}

	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Get(ctx, nil)
	if response == nil {
		err_msg := serviceName + " " + methodName + " non 2XX"
		if err != nil {
			err_msg += " : " + err.Error()
		}
		logger.Error(ctx, errors.New(err_msg), err_msg, nil)
		return nil, errors.New(err_msg)
	}
	if err != nil || response.StatusCode != 200 {
		err = getErrorFromResponse(response, serviceName, methodName)
		if response.StatusCode >= 500 {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		} else {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		}
		return nil, err
	}
	utils.JsonDecode(string(response.Body), &serviceCallResp)

	if logEnabled {
		apiResponse := map[string]interface{}{
			"serviceCallResp": serviceCallResp,
		}
		logger.Info(ctx, "response "+serviceName+" "+methodName, apiResponse)
	}

	return &serviceCallResp.Data, nil

}

func (s *BaseServices) POST(ctx context.Context, apiUrl string, headers map[string]string, payload interface{}, serviceName string, methodName string, loggingEnabled ...bool) (*datatypes.JSON, error) {
	var logEnabled bool = true

	var serviceCallResp dto.ServiceCallResponse

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request"+serviceName+" "+methodName, request)
	}

	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Post(ctx, payload)
	if response == nil {
		err_msg := serviceName + " " + methodName + " non 2XX"
		if err != nil {
			err_msg += " : " + err.Error()
		}
		logger.Error(ctx, errors.New(err_msg), err_msg, nil)
		return nil, errors.New(err_msg)
	}
	if err != nil || response.StatusCode != 200 {
		err = getErrorFromResponse(response, serviceName, methodName)
		if response.StatusCode >= 500 {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		} else {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		}
		return nil, err
	}
	utils.JsonDecode(string(response.Body), &serviceCallResp)

	if logEnabled {
		apiResponse := map[string]interface{}{
			"serviceCallResp": serviceCallResp,
		}
		logger.Info(ctx, "response "+serviceName+" "+methodName, apiResponse)
	}

	return &serviceCallResp.Data, nil

}

// POSTFullResponse makes a POST request and returns the complete service response including request_id, success, response_code, message, and data
func (s *BaseServices) POSTFullResponse(ctx context.Context, apiUrl string, headers map[string]string, payload interface{}, serviceName string, methodName string, loggingEnabled ...bool) (*dto.ServiceCallResponse, error) {
	var logEnabled bool = true

	var serviceCallResp dto.ServiceCallResponse

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request"+serviceName+" "+methodName, request)
	}

	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Post(ctx, payload)
	if response == nil {
		err_msg := serviceName + " " + methodName + " non 2XX"
		if err != nil {
			err_msg += " : " + err.Error()
		}
		logger.Error(ctx, errors.New(err_msg), err_msg, nil)
		return nil, errors.New(err_msg)
	}
	if err != nil || response.StatusCode != 200 {
		if response.StatusCode == 400 && response.Body != nil {
			utils.JsonDecode(string(response.Body), &serviceCallResp)
			if !serviceCallResp.Success && serviceCallResp.ResponseCode > 0 {
				if logEnabled {
					logger.Warn(ctx, "validation error from "+serviceName+" "+methodName, map[string]interface{}{
						"response_code": serviceCallResp.ResponseCode,
						"message":       serviceCallResp.Message,
					})
				}
				return &serviceCallResp, nil
			}
		}

		// For other errors, use the existing error handling
		err = getErrorFromResponse(response, serviceName, methodName)
		if response.StatusCode >= 500 {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		} else {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		}
		return nil, err
	}
	utils.JsonDecode(string(response.Body), &serviceCallResp)

	if logEnabled {
		apiResponse := map[string]interface{}{
			"serviceCallResp": serviceCallResp,
		}
		logger.Info(ctx, "response "+serviceName+" "+methodName, apiResponse)
	}

	return &serviceCallResp, nil

}

func (s *BaseServices) PUT(ctx context.Context, apiUrl string, headers map[string]string, payload interface{}, serviceName string, methodName string, loggingEnabled ...bool) (*datatypes.JSON, error) {
	var logEnabled bool = true

	var serviceCallResp dto.ServiceCallResponse

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request "+serviceName+" "+methodName, request)
	}

	// Send a PUT request
	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Put(ctx, nil, payload)
	if response == nil {
		err_msg := serviceName + " " + methodName + " non 2XX"
		if err != nil {
			err_msg += " : " + err.Error()
		}
		logger.Error(ctx, errors.New(err_msg), err_msg, nil)
		return nil, errors.New(err_msg)
	}
	if err != nil || response.StatusCode != 200 {
		err = getErrorFromResponse(response, serviceName, methodName)
		if response.StatusCode >= 500 {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		} else {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		}
		return nil, err
	}

	utils.JsonDecode(string(response.Body), &serviceCallResp)

	if logEnabled {
		apiResponse := map[string]interface{}{
			"serviceCallResp": serviceCallResp,
		}
		logger.Info(ctx, "response "+serviceName+" "+methodName, apiResponse)
	}

	return &serviceCallResp.Data, nil
}

func (s *BaseServices) PATCH(ctx context.Context, apiUrl string, headers map[string]string, payload interface{}, serviceName string, methodName string, loggingEnabled ...bool) (*datatypes.JSON, error) {
	var logEnabled bool = true

	var serviceCallResp dto.ServiceCallResponse

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request "+serviceName+" "+methodName, request)
	}
	// Send a PATCH request
	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Patch(ctx, nil, payload)
	if response == nil {
		err_msg := serviceName + " " + methodName + " non 2XX"
		if err != nil {
			err_msg += " : " + err.Error()
		}
		logger.Error(ctx, errors.New(err_msg), err_msg, nil)
		return nil, errors.New(err_msg)
	}
	if err != nil || response.StatusCode != 200 {
		err = getErrorFromResponse(response, serviceName, methodName)
		if response.StatusCode >= 500 {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		} else {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		}
		return nil, err
	}

	utils.JsonDecode(string(response.Body), &serviceCallResp)

	if logEnabled {
		apiResponse := map[string]interface{}{
			"serviceCallResp": serviceCallResp,
		}
		logger.Info(ctx, "response "+serviceName+" "+methodName, apiResponse)
	}

	return &serviceCallResp.Data, nil

}

func getErrorFromResponse(response *models.Response, serviceName string, methodName string) error {
	if response == nil {
		return fmt.Errorf("%s %s non 2XX : nil response", serviceName, methodName)
	}

	var (
		message string
		code    string
	)
	var serviceCallResp dto.ServiceCallResponse
	utils.JsonDecode(string(response.Body), &serviceCallResp)
	message = serviceCallResp.Message

	if response.StatusCode == 202 {
		var data map[string]interface{}
		if err := json.Unmarshal(serviceCallResp.Data, &data); err != nil {
			message = fmt.Sprintf("Error unmarshaling data: %s", err)
		}
		if msg, ok := data["message"].(string); ok {
			message = msg
		} else {
			message = "Message field not found"
		}
	}
	if message == "" {
		var goServiceCallResp dto.GoServiceCallErrorResponse
		utils.JsonDecode(string(response.Body), &goServiceCallResp)
		if len(goServiceCallResp.Error.Details) > 0 {
			message = goServiceCallResp.Error.Details[0].Message
			code = cast.ToString(goServiceCallResp.Error.Code)
		} else if goServiceCallResp.Error.Message != "" {
			message = goServiceCallResp.Error.Message
			code = cast.ToString(goServiceCallResp.Error.Code)
		}
	}

	// Fallback: if message is still empty, provide a meaningful default
	if message == "" {
		message = "empty response body"
	}

	switch response.StatusCode {
	case 404, 202:
		return fmt.Errorf(message)
	case 400:
		return fmt.Errorf("%d code%v %v", response.StatusCode, code, message)
	default:
		return fmt.Errorf("%s %s non 2XX (status %d) : %v", serviceName, methodName, response.StatusCode, message)
	}
}

func (s *BaseServices) PostShield(ctx context.Context, apiUrl string, headers map[string]string, payload interface{}, serviceName string, methodName string, loggingEnabled ...bool) (*datatypes.JSON, error) {
	var logEnabled bool = true

	headers = s.buildHeaders(ctx, headers)

	if len(loggingEnabled) > 0 {
		logEnabled = false
	}

	if logEnabled {
		request := map[string]interface{}{
			"apiUrl":  apiUrl,
			"headers": headers,
		}
		logger.Info(ctx, "request"+serviceName+" "+methodName, request)
	}

	response, err := httpclient.SetUrl(apiUrl).SetHeaders(ctx, headers).Post(ctx, payload)

	if err != nil {
		logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		return nil, err
	}

	if response == nil || (response.StatusCode != 200 && response.StatusCode != 201) {
		err = getErrorFromResponse(response, serviceName, methodName)
		if response != nil && response.StatusCode < 500 {
			logger.Warn(ctx, "response "+serviceName+" "+methodName, err)
		} else {
			logger.Error(ctx, err, "error in "+serviceName+" "+methodName, nil)
		}
		return nil, err
	}

	jsonResponse := datatypes.JSON(response.Body)
	return &jsonResponse, nil
}
