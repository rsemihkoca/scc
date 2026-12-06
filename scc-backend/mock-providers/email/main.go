// The mock email provider (see provider.Email for its API). Nobody is ever messaged.
package main

import "scc/mock-providers/provider"

func main() { provider.Serve(provider.Email) }
