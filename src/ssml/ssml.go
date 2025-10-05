package ssml

import (
	"encoding/xml"
	"errors"
	"strings"
)

func unescapeXMLChars(text string) string {
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&amp;", "&")
	return text
}

type SSMLNode struct {
	name       string
	attributes []SSMLAttribute
	children   []SSMLNode
	text       string
}

func (t SSMLNode) isSSMLText() bool {
	return t.attributes == nil && t.children == nil && t.name == ""
}

type SSMLAttribute struct {
	name  string
	value string
}

/**
* ----------------------------------------------------------------------------------------------
 * SSML (Speech Synthesis Markup Language) is a subset of XML specifically
 * designed for controlling synthesis. You can see examples of how the SSML
 * should be parsed in `ssml_test.go`.
 *
 * DO NOT USE ANY PRE-EXISTING XML PARSERS FOR THIS TASK.
 * You may use online references to understand the SSML specification, but DO NOT read
 * online references for implementing an XML/SSML parser.
 * ----------------------------------------------------------------------------------------------
*/

// @TODO: ParseSSML parses the given SSML string and returns the node tree
func ParseSSML(ssml string) (SSMLNode, error) {
	ssml = strings.TrimSpace(ssml)
	// 檢查根標記是否為 <speak
	if !strings.HasPrefix(ssml, "<speak") {
		return SSMLNode{}, errors.New("invalid SSML: root element must be <speak>")
	}

	decoder := xml.NewDecoder(strings.NewReader(ssml))
	// decoder.Strict = false // 避免 namespace 錯誤，Strict=false 允許 decoder 遇到未知或格式錯誤時繼續解析

	var stack []SSMLNode
	var root *SSMLNode

	for {
		tok, err := decoder.RawToken() // 注意 RawToken() 不會自動解析 namespace
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return SSMLNode{}, err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			node := SSMLNode{name: t.Name.Local}
			for _, attr := range t.Attr {
				fullName := attr.Name.Local
				if attr.Name.Space != "" {
					// 用 Space:Local 當 prefix ，而不是 namespace URL http://www.w3.org/XML/1998/namespace
					fullName = attr.Name.Space + ":" + attr.Name.Local
				}
				node.attributes = append(node.attributes, SSMLAttribute{
					name:  fullName,
					value: attr.Value,
				})
			}
			stack = append(stack, node)

		case xml.EndElement:
			if len(stack) == 0 {
				return SSMLNode{}, errors.New("unexpected closing tag")
			}
			node := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if len(stack) == 0 {
				// root 節點
				root = &node
			} else {
				parent := &stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}

		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text != "" {
				node := SSMLNode{text: unescapeXMLChars(text)}
				if len(stack) == 0 {
					return SSMLNode{}, errors.New("text outside root element")
				}
				parent := &stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
		}
	}

	if root == nil {
		return SSMLNode{}, errors.New("empty SSML")
	}
	return *root, nil
}

// @TODO: Recursively extracts text nodes from SSML nodes and join them
func SSMLNodeToText(node SSMLNode) string {
	var sb strings.Builder

	str := unescapeXMLChars(node.text)
	if node.isSSMLText() {
		sb.WriteString(str)
	}

	for _, c := range node.children {
		sb.WriteString(SSMLNodeToText(c))
	}

	return sb.String()
}
