package ssml

import (
	"testing"
)

// Helper function to compare SSMLTags
func compareNodes(t *testing.T, got, want SSMLNode) {
	t.Helper()

	if got.name != want.name {
		t.Errorf("got.name = %q, want.name = %q", got.name, want.name)
	}

	if len(got.attributes) != len(want.attributes) {
		t.Errorf("got.attributes = %v, want.attributes = %v", got.attributes, want.attributes)
	}

	for i, attr := range got.attributes {
		if attr.name != want.attributes[i].name || attr.value != want.attributes[i].value {
			t.Errorf("got.attributes[%d] = %v, want.attributes[%d] = %v", i, attr, i, want.attributes[i])
		}
	}

	if len(got.children) != len(want.children) {
		t.Errorf("got.children = %v, want.children = %v", got.children, want.children)
	}

	for i, child := range got.children {
		compareNodes(t, child, want.children[i])
	}
}

func TestParseSSML(t *testing.T) {
	t.Run("positive cases", func(t *testing.T) {
		t.Run("parse tags with no text content or attributes", func(t *testing.T) {
			tests := []struct {
				input string
				want  SSMLNode
			}{
				{
					input: "  <speak></speak> ",
					want: SSMLNode{
						name:       "speak",
						attributes: []SSMLAttribute{},
						children:   make([]SSMLNode, 0),
						text:       "",
					},
				},
				{
					input: "<speak></speak>",
					want: SSMLNode{
						name:       "speak",
						attributes: []SSMLAttribute{},
						children:   []SSMLNode{},
						text:       "",
					},
				},
				{
					input: "<speak><p><h1></h1></p></speak>",
					want: SSMLNode{
						name:       "speak",
						attributes: []SSMLAttribute{},
						children: []SSMLNode{
							{
								name:       "p",
								attributes: []SSMLAttribute{},
								children: []SSMLNode{
									{
										name:       "h1",
										attributes: []SSMLAttribute{},
										children:   []SSMLNode{},
										text:       "",
									},
								},
								text: "",
							},
						},
					},
				},
			}

			for _, tt := range tests {
				got, err := ParseSSML(tt.input)
				if err != nil {
					t.Errorf("ParseSSML(%q) returned error: %v", tt.input, err)
					continue
				}
				compareNodes(t, got, tt.want)
			}
		})

		t.Run("parse tags with attributes", func(t *testing.T) {
			tests := []struct {
				input string
				want  SSMLNode
			}{
				{
					input: `<speak foo=""></speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "foo", value: ""},
						},
						children: []SSMLNode{},
					},
				},
				{
					input: `<speak foo="bar"></speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "foo", value: "bar"},
						},
						children: []SSMLNode{},
					},
				},
			}

			for _, tt := range tests {
				got, err := ParseSSML(tt.input)
				if err != nil {
					t.Errorf("ParseSSML(%q) returned error: %v", tt.input, err)
					continue
				}
				compareNodes(t, got, tt.want)
			}
		})

		t.Run("parse tags ignoring insignificant whitespace", func(t *testing.T) {
			tests := []struct {
				input string
				want  SSMLNode
			}{
				{
					input: `<speak>   Hello   world   </speak>`,
					want: SSMLNode{
						name:       "speak",
						attributes: []SSMLAttribute{},
						children: []SSMLNode{
							{
								text: "Hello   world",
							},
						},
						text: "",
					},
				},
				{
					input: `<speak  > Hello world </speak>`,
					want: SSMLNode{
						name:       "speak",
						attributes: []SSMLAttribute{},
						children: []SSMLNode{
							{
								name:       "",
								attributes: nil,
								children:   nil,
								text:       "Hello world",
							},
						},
						text: "",
					},
				},
				{
					input: `<speak foo="bar"   baz="qux"  ></speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "foo", value: "bar"},
							{name: "baz", value: "qux"},
						},
						children: []SSMLNode{},
					},
				},
			}

			for _, tt := range tests {
				got, err := ParseSSML(tt.input)
				if err != nil {
					t.Errorf("ParseSSML(%q) returned error: %v", tt.input, err)
					continue
				}
				compareNodes(t, got, tt.want)
			}
		})

		t.Run("parse tags with name spacing", func(t *testing.T) {
			tests := []struct {
				input string
				want  SSMLNode
			}{
				{
					input: `<speak foo:bar="baz"></speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "foo:bar", value: "baz"},
						},
						children: []SSMLNode{},
					},
				},
				{
					input: `<speak xml:lang="en-US" foo:bar="baz" qux:test="value"></speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "xml:lang", value: "en-US"},
							{name: "foo:bar", value: "baz"},
							{name: "qux:test", value: "value"},
						},
						children: []SSMLNode{},
					},
				},
				{
					input: `<speak foo:bar="baz">Hello world</speak>`,
					want: SSMLNode{
						name: "speak",
						attributes: []SSMLAttribute{
							{name: "foo:bar", value: "baz"},
						},
						children: []SSMLNode{
							{
								name:       "",
								attributes: nil,
								children:   nil,
								text:       "Hello world",
							},
						},
					},
				},
			}

			for _, tt := range tests {
				got, err := ParseSSML(tt.input)
				if err != nil {
					t.Errorf("ParseSSML(%q) returned error: %v", tt.input, err)
					continue
				}
				compareNodes(t, got, tt.want)
			}
		})
	})

	t.Run("negative cases", func(t *testing.T) {
		t.Run("throw on tag with no name", func(t *testing.T) {
			invalidInputs := []string{
				"<>Hello world</>",
				"< />",
				"</>",
				"< >",
				"<>",
			}

			for _, input := range invalidInputs {
				_, err := ParseSSML(input)
				if err == nil {
					t.Errorf("ParseSSML(%q) should have returned an error", input)
				}
			}
		})

		t.Run("throw on missing speak tag", func(t *testing.T) {
			invalidInputs := []string{
				"Hello world",
				"<p>Hello world</p>",
				"<p><speak>Hello world</speak></p>",
				"Hello <speak>world</speak>",
			}

			for _, input := range invalidInputs {
				_, err := ParseSSML(input)
				if err == nil {
					t.Errorf("ParseSSML(%q) should have returned an error", input)
				}
			}
		})
	})
}

func TestSSMLNodeToText(t *testing.T) {
	t.Run("converts SSMLTags to text correctly", func(t *testing.T) {
		tests := []struct {
			node SSMLNode
			want string
		}{
			{
				node: SSMLNode{
					name:       "baz",
					attributes: []SSMLAttribute{},
					children:   []SSMLNode{},
				},
				want: "",
			},
			{
				node: SSMLNode{
					name: "baz",
					attributes: []SSMLAttribute{
						{name: "foo", value: "bar"},
					},
					children: []SSMLNode{
						{
							name:       "",
							attributes: nil,
							children:   nil,
							text:       "Hello world",
						},
					},
				},
				want: "Hello world",
			},
			{
				node: SSMLNode{
					name:       "speak",
					attributes: []SSMLAttribute{},
					children: []SSMLNode{
						{
							text: "Hello",
						},
						{
							name:       "p",
							attributes: []SSMLAttribute{},
							children: []SSMLNode{
								{
									text: " baz",
								},
							},
							text: "",
						},
						{
							text: " world",
						},
						{
							name:       "p",
							attributes: []SSMLAttribute{},
							children: []SSMLNode{
								{
									text: " baz",
								},
							},
							text: "",
						},
					},
				},
				want: "Hello baz world baz",
			},
		}

		for _, tt := range tests {
			got := SSMLNodeToText(tt.node)
			if got != tt.want {
				t.Errorf("SSMLTagToText() = %q, want %q", got, tt.want)
			}
		}
	})
}
