package extjvm

import (
	"errors"
	"fmt"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-kit/extutil"
	"slices"
)

var (
	patternAttribute = action_kit_api.ActionParameter{
		Name:        "pattern",
		Label:       "Request mapping",
		Description: new("Which request mapping pattern should be used to match the requests?"),
		Type:        action_kit_api.ActionParameterTypeString,
		Required:    new(true),
		Options: new([]action_kit_api.ParameterOption{
			action_kit_api.ParameterOptionsFromTargetAttribute{
				Attribute: "spring-instance.mvc-mapping",
			},
		}),
	}
	methodAttribute = action_kit_api.ActionParameter{
		Name:               "method",
		Label:              "HTTP method",
		Description:        new("Which HTTP method should be attacked?"),
		Type:               action_kit_api.ActionParameterTypeString,
		Options:            methodsOptions,
		Deprecated:         new(true),
		DeprecationMessage: new("Use the \"HTTP methods\" parameter instead."),
		Group:              new(groupTrafficFilter),
	}
	methodsAttribute = action_kit_api.ActionParameter{
		Name:         "methods",
		Label:        "HTTP methods",
		Description:  new("Which HTTP methods should be attacked?"),
		Type:         action_kit_api.ActionParameterTypeStringArray,
		Required:     new(true),
		DefaultValue: new("*"),
		Options:      methodsOptions,
		Group:        new(groupTrafficFilter),
	}
	methodsOptions = new([]action_kit_api.ParameterOption{
		action_kit_api.ExplicitParameterOption{
			Label: "Any",
			Value: "*",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "GET",
			Value: "GET",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "HEAD",
			Value: "HEAD",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "OPTIONS",
			Value: "OPTIONS",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "TRACE",
			Value: "TRACE",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "POST",
			Value: "POST",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "PUT",
			Value: "PUT",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "PATCH",
			Value: "PATCH",
		},
		action_kit_api.ExplicitParameterOption{
			Label: "DELETE",
			Value: "DELETE",
		},
	})
)

func extractPattern(request action_kit_api.PrepareActionRequestBody) (string, error) {
	pattern := extutil.ToString(request.Config["pattern"])
	if pattern == "" {
		return "", errors.New("pattern is required")
	}
	return pattern, nil
}

func extractMethods(request action_kit_api.PrepareActionRequestBody) ([]string, error) {
	httpMethods := make([]string, 0)

	method := extutil.ToString(request.Config["method"])
	if method != "" {
		log.Info().Msg("`HTTP Method` is deprecated, use `HTTP Methods` instead.")
		httpMethods = append(httpMethods, method)
	}

	httpMethods = append(httpMethods, extutil.ToStringArray(request.Config["methods"])...)
	if len(httpMethods) == 0 {
		return httpMethods, errors.New("pattern is required")
	}

	return httpMethods, nil
}

func extractHandlerMethods(spring *SpringDiscovery, request action_kit_api.PrepareActionRequestBody) ([]string, error) {
	pattern, err := extractPattern(request)
	if err != nil {
		return nil, err
	}

	methods, err := extractMethods(request)
	if err != nil {
		return nil, err
	}

	pid, err := extractPid(request)
	if err != nil {
		return nil, err
	}

	application := spring.findApplication(pid)
	if application == nil {
		return nil, errors.New("spring instance not found")
	}

	if application.MvcMappings == nil {
		return nil, errors.New("spring MVC mappings not found")
	}

	relevantMappings := make([]SpringMvcMapping, 0)
	for _, mapping := range application.MvcMappings {
		if !slices.Contains(mapping.Patterns, pattern) {
			continue
		}
		if slices.Contains(methods, "*") || (len(mapping.Methods) == 0 && slices.Contains(methods, "GET")) {
			relevantMappings = append(relevantMappings, mapping)
		} else {
			for _, mappingMethod := range mapping.Methods {
				if slices.Contains(methods, mappingMethod) {
					relevantMappings = append(relevantMappings, mapping)
					break
				}
			}
		}
	}

	configMethods := make([]string, 0)
	for _, m := range relevantMappings {
		configMethods = append(configMethods, fmt.Sprintf("%s#%s", m.HandlerClass, m.HandlerName))
	}
	return configMethods, nil
}
