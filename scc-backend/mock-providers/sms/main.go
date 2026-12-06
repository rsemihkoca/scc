// The mock SMS provider (see provider.SMS for its API). Nobody is ever messaged.
package main

import "github.com/rsemihkoca/scc/scc-backend/mock-providers/provider"

func main() { provider.Serve(provider.SMS) }
