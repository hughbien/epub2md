package epub

import (
	"encoding/xml"
)

// Wire schemas for container.xml and the OPF package document, matched by
// local element and attribute names: the ecosystem's namespaces are broad but
// local names are stable.

type containerXML struct {
	Rootfiles []opfRootfile `xml:"rootfiles>rootfile"`
}

type opfRootfile struct {
	FullPath string `xml:"full-path,attr"`
}

// parseContainer picks the first rootfile: the only thing container.xml is
// good for is pointing at the package document.
func parseContainer(data []byte) (string, error) {
	var doc containerXML
	if err := xml.Unmarshal(data, &doc); err != nil {
		return "", err
	}
	for _, rootfile := range doc.Rootfiles {
		if rootfile.FullPath != "" {
			return rootfile.FullPath, nil
		}
	}
	return "", nil
}

type opfPackage struct {
	Metadata opfMetadata `xml:"metadata"`
	Manifest opfManifest `xml:"manifest"`
	Spine    opfSpine    `xml:"spine"`
}

type opfMetadata struct {
	Titles   []string `xml:"title"`
	Creators []string `xml:"creator"`
}

type opfManifest struct {
	Items []opfItem `xml:"item"`
}

type opfItem struct {
	ID         string `xml:"id,attr"`
	Href       string `xml:"href,attr"`
	MediaType  string `xml:"media-type,attr"`
	Properties string `xml:"properties,attr"`
}

type opfSpine struct {
	ItemRefs []opfItemRef `xml:"itemref"`
}

type opfItemRef struct {
	IDRef  string `xml:"idref,attr"`
	Linear string `xml:"linear,attr"`
}

func parseOPF(data []byte) (opfPackage, error) {
	var pkg opfPackage
	err := xml.Unmarshal(data, &pkg)
	return pkg, err
}
