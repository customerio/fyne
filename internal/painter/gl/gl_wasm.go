//go:build wasm || test_web_driver

package gl

import (
	"math"

	"fyne.io/fyne/v2/internal/painter/gl/webgl"
)

const (
	arrayBuffer           = webgl.ARRAY_BUFFER
	bitColorBuffer        = webgl.COLOR_BUFFER_BIT
	bitDepthBuffer        = webgl.DEPTH_BUFFER_BIT
	clampToEdge           = webgl.CLAMP_TO_EDGE
	colorFormatRGBA       = webgl.RGBA
	compileStatus         = webgl.COMPILE_STATUS
	constantAlpha         = webgl.CONSTANT_ALPHA
	float                 = webgl.FLOAT
	fragmentShader        = webgl.FRAGMENT_SHADER
	front                 = webgl.FRONT
	back                  = webgl.BACK
	glFalse               = webgl.FALSE
	linkStatus            = webgl.LINK_STATUS
	maxTextureSizeParam   = webgl.MAX_TEXTURE_SIZE
	one                   = webgl.ONE
	zero                  = webgl.ZERO
	oneMinusConstantAlpha = webgl.ONE_MINUS_CONSTANT_ALPHA
	oneMinusSrcAlpha      = webgl.ONE_MINUS_SRC_ALPHA
	scissorTest           = webgl.SCISSOR_TEST
	srcAlpha              = webgl.SRC_ALPHA
	staticDraw            = webgl.STATIC_DRAW
	texture0              = webgl.TEXTURE0
	texture1              = webgl.TEXTURE1
	texture2D             = webgl.TEXTURE_2D
	textureNearest        = webgl.NEAREST
	textureMinFilter      = webgl.TEXTURE_MIN_FILTER
	textureMagFilter      = webgl.TEXTURE_MAG_FILTER
	textureWrapS          = webgl.TEXTURE_WRAP_S
	textureWrapT          = webgl.TEXTURE_WRAP_T
	triangles             = webgl.TRIANGLES
	triangleStrip         = webgl.TRIANGLE_STRIP
	unsignedByte          = webgl.UNSIGNED_BYTE
	vertexShader          = webgl.VERTEX_SHADER
)

type (
	// Attribute represents a GL attribute
	Attribute webgl.Attrib
	// Buffer represents a GL buffer
	Buffer webgl.Buffer
	// Program represents a compiled GL program
	Program webgl.Program
	// Shader represents a GL shader
	Shader webgl.Shader
	// Uniform represents a GL uniform
	Uniform webgl.Uniform
)

var (
	noBuffer          = Buffer(webgl.NoBuffer)
	noProgram         = Program(webgl.NoProgram)
	noShader          = Shader(webgl.NoShader)
	textureFilterToGL = [...]int32{webgl.LINEAR, webgl.NEAREST, webgl.LINEAR}
)

// glyphAtlasSupported enables batched atlas text; see atlas.go.
const glyphAtlasSupported = true

func (p *painter) Init() {
	p.ctx = &xjsContext{}
	p.maxTextureSize = p.ctx.GetInteger(maxTextureSizeParam)
	webgl.Disable(webgl.DEPTH_TEST)
	webgl.Enable(webgl.BLEND)
	p.logError()
	p.programs = p.compilePrograms()
}

type xjsContext struct{}

var _ context = (*xjsContext)(nil)

func (c *xjsContext) ActiveTexture(textureUnit uint32) {
	webgl.ActiveTexture(webgl.Enum(textureUnit))
}

func (c *xjsContext) AttachShader(program Program, shader Shader) {
	webgl.AttachShader(webgl.Program(program), webgl.Shader(shader))
}

func (c *xjsContext) BindBuffer(target uint32, buf Buffer) {
	webgl.BindBuffer(webgl.Enum(target), webgl.Buffer(buf))
}

func (c *xjsContext) BindTexture(target uint32, texture Texture) {
	webgl.BindTexture(webgl.Enum(target), webgl.Texture(texture))
}

func (c *xjsContext) BlendColor(r, g, b, a float32) {
	webgl.BlendColor(r, g, b, a)
}

func (c *xjsContext) BlendFunc(srcFactor, destFactor uint32) {
	webgl.BlendFunc(webgl.Enum(srcFactor), webgl.Enum(destFactor))
}

func (c *xjsContext) BufferData(target uint32, points []float32, usage uint32) {
	webgl.BufferData(webgl.Enum(target), toLEByteOrder(points...), webgl.Enum(usage))
}

func (c *xjsContext) BufferSubData(target uint32, points []float32) {
	data := toLEByteOrder(points...)
	webgl.BufferSubData(webgl.Enum(target), 0, data)
}

func (c *xjsContext) Clear(mask uint32) {
	webgl.Clear(webgl.Enum(mask))
}

func (c *xjsContext) ClearColor(r, g, b, a float32) {
	webgl.ClearColor(r, g, b, a)
}

func (c *xjsContext) CompileShader(shader Shader) {
	webgl.CompileShader(webgl.Shader(shader))
}

func (c *xjsContext) CreateBuffer() Buffer {
	return Buffer(webgl.CreateBuffer())
}

func (c *xjsContext) CreateProgram() Program {
	return Program(webgl.CreateProgram())
}

func (c *xjsContext) CreateShader(typ uint32) Shader {
	return Shader(webgl.CreateShader(webgl.Enum(typ)))
}

func (c *xjsContext) CreateTexture() (texture Texture) {
	return Texture(webgl.CreateTexture())
}

func (c *xjsContext) DeleteBuffer(buffer Buffer) {
	webgl.DeleteBuffer(webgl.Buffer(buffer))
}

func (c *xjsContext) DeleteProgram(program Program) {
	webgl.DeleteProgram(webgl.Program(program))
}

func (c *xjsContext) DeleteTexture(texture Texture) {
	webgl.DeleteTexture(webgl.Texture(texture))
}

func (c *xjsContext) Disable(capability uint32) {
	webgl.Disable(webgl.Enum(capability))
}

func (c *xjsContext) DrawArrays(mode uint32, first, count int) {
	webgl.DrawArrays(webgl.Enum(mode), first, count)
}

func (c *xjsContext) Enable(capability uint32) {
	webgl.Enable(webgl.Enum(capability))
}

func (c *xjsContext) EnableVertexAttribArray(attribute Attribute) {
	webgl.EnableVertexAttribArray(webgl.Attrib(attribute))
}

func (c *xjsContext) GetAttribLocation(program Program, name string) Attribute {
	return Attribute(webgl.GetAttribLocation(webgl.Program(program), name))
}

func (c *xjsContext) GetError() uint32 {
	return uint32(webgl.GetError())
}

func (c *xjsContext) GetInteger(pname uint32) int {
	return webgl.GetInteger(webgl.Enum(pname))
}

func (c *xjsContext) GetProgrami(program Program, param uint32) int {
	return webgl.GetProgrami(webgl.Program(program), webgl.Enum(param))
}

func (c *xjsContext) GetProgramInfoLog(program Program) string {
	return webgl.GetProgramInfoLog(webgl.Program(program))
}

func (c *xjsContext) GetShaderi(shader Shader, param uint32) int {
	return webgl.GetShaderi(webgl.Shader(shader), webgl.Enum(param))
}

func (c *xjsContext) GetShaderInfoLog(shader Shader) string {
	return webgl.GetShaderInfoLog(webgl.Shader(shader))
}

func (c *xjsContext) GetUniformLocation(program Program, name string) Uniform {
	return Uniform(webgl.GetUniformLocation(webgl.Program(program), name))
}

func (c *xjsContext) LinkProgram(program Program) {
	webgl.LinkProgram(webgl.Program(program))
}

func (c *xjsContext) CopyTexSubImage2D(target uint32, level, xoffset, yoffset, x, y, width, height int) {
	webgl.CopyTexSubImage2D(webgl.Enum(target), level, xoffset, yoffset, x, y, width, height)
}

func (c *xjsContext) ReadBuffer(_ uint32) {
}

func (c *xjsContext) ReadPixels(x, y, width, height int, colorFormat, typ uint32, pixels []uint8) {
	webgl.ReadPixels(pixels, x, y, width, height, webgl.Enum(colorFormat), webgl.Enum(typ))
}

func (c *xjsContext) ShaderSource(shader Shader, source string) {
	webgl.ShaderSource(webgl.Shader(shader), source)
}

func (c *xjsContext) Scissor(x, y, w, h int32) {
	webgl.Scissor(x, y, w, h)
}

func (c *xjsContext) TexImage2D(target uint32, level, width, height int, colorFormat, typ uint32, data []uint8) {
	var jsData interface{}
	if len(data) > 0 {
		jsData = data
	}
	webgl.TexImage2D(
		webgl.Enum(target),
		level,
		width,
		height,
		webgl.Enum(colorFormat),
		webgl.Enum(typ),
		jsData,
	)
}

func (c *xjsContext) TexSubImage2D(target uint32, level, x, y, width, height int, colorFormat, typ uint32, data []uint8) {
	webgl.TexSubImage2D(webgl.Enum(target), level, x, y, width, height, webgl.Enum(colorFormat), webgl.Enum(typ), data)
}

func (c *xjsContext) TexParameteri(target, param uint32, value int32) {
	webgl.TexParameteri(webgl.Enum(target), webgl.Enum(param), int(value))
}

func (c *xjsContext) Uniform1f(uniform Uniform, v float32) {
	webgl.Uniform1f(webgl.Uniform(uniform), v)
}

func (c *xjsContext) Uniform1fv(uniform Uniform, v []float32) {
	webgl.Uniform1fv(webgl.Uniform(uniform), v)
}

func (c *xjsContext) Uniform1i(uniform Uniform, v int32) {
	webgl.Uniform1i(webgl.Uniform(uniform), int(v))
}

func (c *xjsContext) Uniform2f(uniform Uniform, v0, v1 float32) {
	webgl.Uniform2f(webgl.Uniform(uniform), v0, v1)
}

func (c *xjsContext) Uniform2fv(uniform Uniform, v []float32) {
	webgl.Uniform2fv(webgl.Uniform(uniform), v)
}

func (c *xjsContext) Uniform4f(uniform Uniform, v0, v1, v2, v3 float32) {
	webgl.Uniform4f(webgl.Uniform(uniform), v0, v1, v2, v3)
}

func (c *xjsContext) UseProgram(program Program) {
	webgl.UseProgram(webgl.Program(program))
}

func (c *xjsContext) VertexAttribPointerWithOffset(attribute Attribute, size int, typ uint32, normalized bool, stride, offset int) {
	webgl.VertexAttribPointer(webgl.Attrib(attribute), size, webgl.Enum(typ), normalized, stride, offset)
}

func (c *xjsContext) Viewport(x, y, width, height int) {
	webgl.Viewport(x, y, width, height)
}

// toLEByteOrder returns the byte representation of float32 values in little endian byte order.
func toLEByteOrder(values ...float32) []byte {
	b := make([]byte, 4*len(values))
	for i, v := range values {
		u := math.Float32bits(v)
		b[4*i+0] = byte(u >> 0)
		b[4*i+1] = byte(u >> 8)
		b[4*i+2] = byte(u >> 16)
		b[4*i+3] = byte(u >> 24)
	}
	return b
}
