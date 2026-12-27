/*
 * SPDX-FileCopyrightText: The terraform-provider-ipcalc Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/function"
)

var _ function.Function = (*ReverseDnsFunction)(nil)

func NewReverseDnsFunction() function.Function {
	return &ReverseDnsFunction{}
}

type ReverseDnsFunction struct{}

func (f *ReverseDnsFunction) Metadata(_ context.Context, _ function.MetadataRequest, response *function.MetadataResponse) {
	response.Name = "reverse_dns"
}

func (f *ReverseDnsFunction) Definition(_ context.Context, _ function.DefinitionRequest, response *function.DefinitionResponse) {
	response.Definition = function.Definition{
		Summary:     "Calculate the reverse DNS name of an IP address",
		Description: "Accepts both IPv4 and IPv6 addresses and outputs their reverse DNS entry: the in-addr.arpa. name for an IPv4 address and the nibble ip6.arpa. name for an IPv6 address. An IPv6 address that embeds an IPv4 address, such as the IPv4-mapped ::ffff:192.0.2.1, gets its ip6.arpa. name; pass the dotted IPv4 form for the in-addr.arpa. name.",

		Parameters: []function.Parameter{
			function.StringParameter{
				Name:        "ip_address",
				Description: "The IPv4 or IPv6 address itself",
			},
		},
		Return: function.StringReturn{},
	}
}

func (f *ReverseDnsFunction) Run(ctx context.Context, request function.RunRequest, response *function.RunResponse) {
	var input string

	response.Error = function.ConcatFuncErrors(response.Error, request.Arguments.Get(ctx, &input))

	ipAddress := net.ParseIP(input)
	if ipAddress == nil {
		response.Error = function.ConcatFuncErrors(response.Error,
			function.NewArgumentFuncError(0, fmt.Sprintf("Cannot parse IP address '%s'", input)))
		return
	}

	// The textual form decides the family. net.IP.To4 also unmaps
	// ::ffff:a.b.c.d, which is an IPv6 address with its own ip6.arpa. name.
	var result string
	if strings.Contains(input, ":") {
		result = ReverseDNSIPv6(ipAddress)
	} else {
		result = ReverseDNSIPv4(ipAddress.To4().String())
	}

	response.Error = function.ConcatFuncErrors(response.Error, response.Result.Set(ctx, result))
}
