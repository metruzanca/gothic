package gothic

// PageProps identifies a page and carries its typed props.
type PageProps struct {
	// Name identifies the page, for host logs and client navigation.
	Name string
	// Props is the typed data the page receives.
	Props any
}
