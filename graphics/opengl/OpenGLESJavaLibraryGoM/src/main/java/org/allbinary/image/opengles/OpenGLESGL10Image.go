/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
 * 
 * By agreeing to this license you and any business entity you represent are
 * legally bound to the AllBinary Open License Version 1 legal agreement.
 * 
 * You may obtain the AllBinary Open License Version 1 legal agreement from
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
 * 
 * Created By: Travis Berthelot
 *  
 */
// Generated Code Do Not Modify

package allbinary

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit

type OpenGLESGL10Image struct {
    OpenGLESImage
    TextureVertexFloatBuffer *FloatBuffer
    RealOpenGLESImageDraw *OpenGLESImageDraw
    OpenGLESImageDraw *OpenGLESImageDraw
}


func (this *OpenGLESGL10Image) initFields() {
    this.TextureVertexFloatBuffer = ByteBuffer_AllocateDirect(4 * 4 * 2).Order(ByteOrder_NativeOrder()).AsFloatBuffer()
    this.RealOpenGLESImageDraw = &NewOpenGLESGL10Image_Anonymous1(this, NewOpenGLESImageDraw()).OpenGLESImageDraw
    this.OpenGLESImageDraw = OpenGLESImageDraw_GetInstance()
}


func NewOpenGLESGL10Image(image IImage, bitmapFactory IPlatformBitmapBaseFactory, textureFactory IPlatformTextureBaseFactory) *OpenGLESGL10Image {
    this := &OpenGLESGL10Image{}
        this.OpenGLESImage = *NewOpenGLESImage(image, bitmapFactory, textureFactory)
        this.initFields()
        this.InitVertices()
    return this
}


func (this *OpenGLESGL10Image) InitVertices() {
        this.TextureVertexFloatBuffer.Put(0)
        this.TextureVertexFloatBuffer.Put(1)
        this.TextureVertexFloatBuffer.Put(1)
        this.TextureVertexFloatBuffer.Put(1)
        this.TextureVertexFloatBuffer.Put(0)
        this.TextureVertexFloatBuffer.Put(0)
        this.TextureVertexFloatBuffer.Put(1)
        this.TextureVertexFloatBuffer.Put(0)
        this.TextureVertexFloatBuffer.Rewind()
}


func (this *OpenGLESGL10Image) Set(gl GL) {
        var gl10 GL10 = func() GL10 { value := any(gl); if value == nil { var zero GL10; return zero }; return value.(GL10) }(); _ = gl10
        if this.OpenGLESImage.InitTexture(gl10) {
            this.TextureFactory.Load(gl10, GL10_GL_TEXTURE_2D, 0, this, 0, true)
            gl10.GlDisable(GL10_GL_TEXTURE_2D)
            this.OpenGLESImageDraw = this.RealOpenGLESImageDraw
            OpenGLLogUtil_GetInstance().LogError(gl10, this)
        }
}


func (this *OpenGLESGL10Image) DrawRegion(gl GL10, viewHeight int, x_src float32, y_src float32, width float32, height float32, x int, y int, z int) {
        this.OpenGLESImageDraw.DrawRegion(gl, viewHeight, x_src, y_src, width, height, x, y, z)
}


func (this *OpenGLESGL10Image) Draw(gl GL10, x int, y int, z int) {
        this.OpenGLESImageDraw.Draw(gl, x, y, z)
}

// Java anonymous class body: new OpenGLESImageDraw() { ... }
type OpenGLESGL10Image_Anonymous1 struct {
    OpenGLESImageDraw
    Outer *OpenGLESGL10Image
    jfield_glUtil *GLUtil
    jfield_displayInfoSingleton *DisplayInfoSingleton
    jfield_textureVertexFloatBuffer *FloatBuffer
    jfield_regionTextureRectangleFloatArray []float32
    jfield_regionTextureVertexFloatBuffer *FloatBuffer
    jfield_regionRectangleFloatArray []float32
    jfield_regionRectangleVertexFloatBuffer *FloatBuffer
    jfield_openGLESImageProperties *OpenGLESImageProperties
}

func NewOpenGLESGL10Image_Anonymous1(outer *OpenGLESGL10Image, base *OpenGLESImageDraw) *OpenGLESGL10Image_Anonymous1 {
    this := &OpenGLESGL10Image_Anonymous1{}
    this.OpenGLESImageDraw = *base
    this.Outer = outer
    jself := this; _ = jself
    this.jfield_glUtil = GLUtil_GetInstance()
    this.jfield_displayInfoSingleton = DisplayInfoSingleton_GetInstance()
    func(this *OpenGLESGL10Image) { jself.jfield_textureVertexFloatBuffer = this.TextureVertexFloatBuffer }(outer)
    this.jfield_regionTextureRectangleFloatArray = make([]float32, 8)
    this.jfield_regionTextureVertexFloatBuffer = ByteBuffer_AllocateDirect(4 * 4 * 2).Order(ByteOrder_NativeOrder()).AsFloatBuffer()
    this.jfield_regionRectangleFloatArray = []float32{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
    this.jfield_regionRectangleVertexFloatBuffer = ByteBuffer_AllocateDirect(4 * 4 * 3).Order(ByteOrder_NativeOrder()).AsFloatBuffer()
    func(this *OpenGLESGL10Image) { jself.jfield_openGLESImageProperties = this.OpenGLESImageProperties }(outer)
    return this
}

    func (jself *OpenGLESGL10Image_Anonymous1) DrawRegion(gl GL10, viewHeight int, x_src float32, y_src float32, width float32, height float32, x int, y int, z int) {
        this := jself.Outer
        _ = this
        jfield_glUtil := jself.jfield_glUtil
        _ = jfield_glUtil
        jfield_displayInfoSingleton := jself.jfield_displayInfoSingleton
        _ = jfield_displayInfoSingleton
        jfield_textureVertexFloatBuffer := jself.jfield_textureVertexFloatBuffer
        _ = jfield_textureVertexFloatBuffer
        jfield_regionTextureRectangleFloatArray := jself.jfield_regionTextureRectangleFloatArray
        _ = jfield_regionTextureRectangleFloatArray
        jfield_regionTextureVertexFloatBuffer := jself.jfield_regionTextureVertexFloatBuffer
        _ = jfield_regionTextureVertexFloatBuffer
        jfield_regionRectangleFloatArray := jself.jfield_regionRectangleFloatArray
        _ = jfield_regionRectangleFloatArray
        jfield_regionRectangleVertexFloatBuffer := jself.jfield_regionRectangleVertexFloatBuffer
        _ = jfield_regionRectangleVertexFloatBuffer
        jfield_openGLESImageProperties := jself.jfield_openGLESImageProperties
        _ = jfield_openGLESImageProperties
            var imageWidth int = this.GetWidth(); _ = imageWidth
            var imageHeight int = this.GetHeight(); _ = imageHeight
            jfield_regionRectangleFloatArray[7] = float32(viewHeight)
            jfield_regionRectangleFloatArray[1] = jfield_regionRectangleFloatArray[7] - height
            jfield_regionRectangleFloatArray[3] = width
            jfield_regionRectangleFloatArray[4] = jfield_regionRectangleFloatArray[1]
            jfield_regionRectangleFloatArray[9] = jfield_regionRectangleFloatArray[3]
            jfield_regionRectangleFloatArray[10] = jfield_regionRectangleFloatArray[7]
            jfield_regionTextureRectangleFloatArray[0] = x_src / float32(imageWidth)
            jfield_regionTextureRectangleFloatArray[1] = (y_src + height) / float32(imageHeight)
            jfield_regionTextureRectangleFloatArray[2] = (x_src + width) / float32(imageWidth)
            jfield_regionTextureRectangleFloatArray[3] = jfield_regionTextureRectangleFloatArray[1]
            jfield_regionTextureRectangleFloatArray[4] = jfield_regionTextureRectangleFloatArray[0]
            jfield_regionTextureRectangleFloatArray[5] = y_src / float32(imageHeight)
            jfield_regionTextureRectangleFloatArray[6] = jfield_regionTextureRectangleFloatArray[2]
            jfield_regionTextureRectangleFloatArray[7] = jfield_regionTextureRectangleFloatArray[5]
            var u_center float32 = (jfield_regionTextureRectangleFloatArray[0] + jfield_regionTextureRectangleFloatArray[2]) / 2.0; _ = u_center
            var v_center float32 = (jfield_regionTextureRectangleFloatArray[5] + jfield_regionTextureRectangleFloatArray[1]) / 2.0; _ = v_center
            jfield_glUtil.RotateUVs(jfield_regionTextureRectangleFloatArray, float32(-jfield_openGLESImageProperties.Angle), u_center, v_center)
            gl.GlPushMatrix()
            var imageProcessor IOpenGLESImageProcessor = this.ImageProcessor; _ = imageProcessor
            this.OpenGLESImageTranslate.Translate(gl, this, float32(x), float32(-y))
            imageProcessor.Scale(gl, jfield_openGLESImageProperties.ScaleX, jfield_openGLESImageProperties.ScaleY)
            imageProcessor.ColorMask(gl, jfield_openGLESImageProperties.Redf, jfield_openGLESImageProperties.Greenf, jfield_openGLESImageProperties.Bluef, jfield_openGLESImageProperties.Alphaf)
            this.OpenGLESImageTranslate.Translate2(gl, this)
            jfield_regionRectangleVertexFloatBuffer.Put(jfield_regionRectangleFloatArray)
            jfield_glUtil.Position(jfield_regionRectangleVertexFloatBuffer, 0)
            gl.GlVertexPointer(3, GL10_GL_FLOAT, 0, jfield_regionRectangleVertexFloatBuffer)
            gl.GlEnableClientState(GL10_GL_VERTEX_ARRAY)
            gl.GlEnable(GL10_GL_TEXTURE_2D)
            gl.GlBindTexture(GL10_GL_TEXTURE_2D, jfield_openGLESImageProperties.TextureID)
            gl.GlEnableClientState(GL10_GL_TEXTURE_COORD_ARRAY)
            jfield_regionTextureVertexFloatBuffer.Put(jfield_regionTextureRectangleFloatArray)
            jfield_glUtil.Position(jfield_regionTextureVertexFloatBuffer, 0)
            gl.GlTexCoordPointer(2, GL10_GL_FLOAT, 0, jfield_regionTextureVertexFloatBuffer)
            gl.GlDrawArrays(GL10_GL_TRIANGLE_STRIP, 0, 4)
            gl.GlDisableClientState(GL10_GL_VERTEX_ARRAY)
            gl.GlDisableClientState(GL10_GL_TEXTURE_COORD_ARRAY)
            gl.GlDisable(GL10_GL_TEXTURE_2D)
            gl.GlPopMatrix()
    }

    func (jself *OpenGLESGL10Image_Anonymous1) Draw(gl GL10, x int, y int, z int) {
        this := jself.Outer
        _ = this
        jfield_glUtil := jself.jfield_glUtil
        _ = jfield_glUtil
        jfield_displayInfoSingleton := jself.jfield_displayInfoSingleton
        _ = jfield_displayInfoSingleton
        jfield_textureVertexFloatBuffer := jself.jfield_textureVertexFloatBuffer
        _ = jfield_textureVertexFloatBuffer
        jfield_regionTextureRectangleFloatArray := jself.jfield_regionTextureRectangleFloatArray
        _ = jfield_regionTextureRectangleFloatArray
        jfield_regionTextureVertexFloatBuffer := jself.jfield_regionTextureVertexFloatBuffer
        _ = jfield_regionTextureVertexFloatBuffer
        jfield_regionRectangleFloatArray := jself.jfield_regionRectangleFloatArray
        _ = jfield_regionRectangleFloatArray
        jfield_regionRectangleVertexFloatBuffer := jself.jfield_regionRectangleVertexFloatBuffer
        _ = jfield_regionRectangleVertexFloatBuffer
        jfield_openGLESImageProperties := jself.jfield_openGLESImageProperties
        _ = jfield_openGLESImageProperties
            var width int = this.GetWidth(); _ = width
            var height int = this.GetHeight(); _ = height
            jfield_regionRectangleFloatArray[7] = float32(jfield_displayInfoSingleton.GetLastHeight())
            jfield_regionRectangleFloatArray[1] = jfield_regionRectangleFloatArray[7] - float32(height)
            jfield_regionRectangleFloatArray[3] = float32(width)
            jfield_regionRectangleFloatArray[4] = jfield_regionRectangleFloatArray[1]
            jfield_regionRectangleFloatArray[9] = jfield_regionRectangleFloatArray[3]
            jfield_regionRectangleFloatArray[10] = jfield_regionRectangleFloatArray[7]
            jfield_regionTextureRectangleFloatArray[0] = 0
            jfield_regionTextureRectangleFloatArray[1] = 1
            jfield_regionTextureRectangleFloatArray[2] = 1
            jfield_regionTextureRectangleFloatArray[3] = 1
            jfield_regionTextureRectangleFloatArray[4] = 0
            jfield_regionTextureRectangleFloatArray[5] = 0
            jfield_regionTextureRectangleFloatArray[6] = 1
            jfield_regionTextureRectangleFloatArray[7] = 0
            gl.GlPushMatrix()
            this.OpenGLESImageTranslate.Translate(gl, this, float32(x), float32(-y))
            var imageProcessor IOpenGLESImageProcessor = this.ImageProcessor; _ = imageProcessor
            imageProcessor.Scale(gl, jfield_openGLESImageProperties.ScaleX, jfield_openGLESImageProperties.ScaleY)
            imageProcessor.ColorMask(gl, jfield_openGLESImageProperties.Redf, jfield_openGLESImageProperties.Greenf, jfield_openGLESImageProperties.Bluef, jfield_openGLESImageProperties.Alphaf)
            this.OpenGLESImageTranslate.Translate2(gl, this)
            jfield_regionRectangleVertexFloatBuffer.Put(jfield_regionRectangleFloatArray)
            jfield_glUtil.Position(jfield_regionRectangleVertexFloatBuffer, 0)
            gl.GlVertexPointer(3, GL10_GL_FLOAT, 0, jfield_regionRectangleVertexFloatBuffer)
            gl.GlEnableClientState(GL10_GL_VERTEX_ARRAY)
            gl.GlEnable(GL10_GL_TEXTURE_2D)
            gl.GlBindTexture(GL10_GL_TEXTURE_2D, jfield_openGLESImageProperties.TextureID)
            gl.GlEnableClientState(GL10_GL_TEXTURE_COORD_ARRAY)
            jfield_glUtil.RotateUVs(jfield_regionTextureRectangleFloatArray, float32(-jfield_openGLESImageProperties.Angle), 0.5, 0.5)
            jfield_glUtil.Position(jfield_textureVertexFloatBuffer, 0)
            jfield_textureVertexFloatBuffer.Put(jfield_regionTextureRectangleFloatArray)
            jfield_glUtil.Position(jfield_textureVertexFloatBuffer, 0)
            gl.GlTexCoordPointer(2, GL10_GL_FLOAT, 0, jfield_textureVertexFloatBuffer)
            gl.GlDrawArrays(GL10_GL_TRIANGLE_STRIP, 0, 4)
            gl.GlDisableClientState(GL10_GL_VERTEX_ARRAY)
            gl.GlDisableClientState(GL10_GL_TEXTURE_COORD_ARRAY)
            gl.GlDisable(GL10_GL_TEXTURE_2D)
            gl.GlPopMatrix()
    }

