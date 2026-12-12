package gothic

// DefaultCSRFHeader is the request header the client runtime sends the CSRF
// token in unless a host sets ClientConfig.CSRFHeader.
const DefaultCSRFHeader = "X-Gothic-Csrf"
