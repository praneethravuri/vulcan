package design

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("aspect-ratio", aspectRatio)
	reg.MustRegister("border-radius", borderRadius)
	reg.MustRegister("css-shadow", cssShadow)
	reg.MustRegister("text-shadow-generator", textShadowGenerator)
	reg.MustRegister("gradient-generator", gradientGenerator)
	reg.MustRegister("glassmorphism-generator", glassmorphismGenerator)
	reg.MustRegister("neumorphism-generator", neumorphismGenerator)
	reg.MustRegister("neo-brutalism-generator", neoBrutalismGenerator)
	reg.MustRegister("css-blob-generator", cssBlobGenerator)
	reg.MustRegister("css-button-generator", cssButtonGenerator)
	reg.MustRegister("css-noise-generator", cssNoiseGenerator)
	reg.MustRegister("dpi-calculator", dpiCalculator)
	reg.MustRegister("spacing-calculator", spacingCalculator)
	reg.MustRegister("type-scale", typeScale)
	reg.MustRegister("responsive-font-calculator", responsiveFontCalculator)
	reg.MustRegister("palette-generator", paletteGenerator)
	reg.MustRegister("font-pairing", fontPairing)
	reg.MustRegister("font-inspector", fontInspector)
	reg.MustRegister("svg-inspector", svgInspector)
	reg.MustRegister("svg-optimizer", svgOptimizer)
	reg.MustRegister("svg-tools", svgTools)
}
