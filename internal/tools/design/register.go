package design

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("aspect-ratio", aspectRatio,
		registry.Flag("height", 1080, "Height in pixels"),
		registry.Flag("width", 1920, "Width in pixels"),
	)
	reg.MustRegister("border-radius", borderRadius,
		registry.Flag("radius", "8px", "CSS border radius"),
	)
	reg.MustRegister("css-shadow", shadowCSS("box-shadow", "0", "4px", "12px", "rgba(0,0,0,.2)"),
		registry.Flag("blur", "12px", "CSS blur radius"),
		registry.Flag("color", "rgba(0,0,0,.2)", "CSS color"),
		registry.Flag("x", "0", "Horizontal offset as a CSS length"),
		registry.Flag("y", "4px", "Vertical offset as a CSS length"),
	)
	reg.MustRegister("text-shadow-generator", shadowCSS("text-shadow", "1px", "1px", "2px", "#000"),
		registry.Flag("blur", "2px", "CSS blur radius"),
		registry.Flag("color", "#000", "CSS color"),
		registry.Flag("x", "1px", "Horizontal offset as a CSS length"),
		registry.Flag("y", "1px", "Vertical offset as a CSS length"),
	)
	reg.MustRegister("gradient-generator", gradientGenerator,
		registry.Flag("angle", "135deg", "CSS gradient angle"),
		registry.Flag("from", "#111", "Starting CSS color"),
		registry.Flag("to", "#666", "Ending CSS color"),
	)
	reg.MustRegister("glassmorphism-generator", staticCSS(`background: rgba(255,255,255,.15);
backdrop-filter: blur(12px);
border: 1px solid rgba(255,255,255,.3);
`))
	reg.MustRegister("neumorphism-generator", staticCSS(`background: #e0e0e0;
box-shadow: 8px 8px 16px #bebebe, -8px -8px 16px #ffffff;
border-radius: 16px;
`))
	reg.MustRegister("neo-brutalism-generator", staticCSS(`background: #ffeb3b;
border: 3px solid #000;
box-shadow: 6px 6px 0 #000;
`))
	reg.MustRegister("css-button-generator", staticCSS(`.btn {
  display: inline-flex;
  padding: 0.75rem 1.25rem;
  border-radius: 999px;
  background: #111;
  color: #fff;
  text-decoration: none;
}
`))
	reg.MustRegister("dpi-calculator", dpiCalculator,
		registry.Flag("inches", 1.0, "Length in inches"),
		registry.Flag("px", 300.0, "Size in pixels"),
	)
	reg.MustRegister("spacing-calculator", spacingCalculator,
		registry.Flag("base", 8.0, "Base size in pixels"),
		registry.DecimalFlag("steps", 6, "Number of scale steps"),
	)
	reg.MustRegister("type-scale", typeScale,
		registry.Flag("base", 16.0, "Base size in pixels"),
		registry.Flag("ratio", 1.25, "Ratio between consecutive sizes"),
		registry.DecimalFlag("steps", 6, "Number of scale steps"),
	)
	reg.MustRegister("responsive-font-calculator", responsiveFontCalculator,
		registry.Flag("max", "2rem", "Maximum CSS length"),
		registry.Flag("min", "1rem", "Minimum CSS length"),
		registry.Flag("preferred", "2vw", "Preferred CSS length"),
	)
	reg.MustRegister("palette-generator", paletteGenerator,
		registry.Flag("base", "#336699", "Base hex color"),
	)
	reg.MustRegister("font-pairing", staticText("heading: Fraunces\nbody: Source Sans 3\nmono: IBM Plex Mono\n"))
	reg.MustRegister("svg-inspector", svgInspector)
	reg.MustRegister("svg-optimizer", svgOptimizer)
}
