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

type ImageUtil struct {
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    CommonSeps *CommonSeps
    IIOIMAGE_POOL_NAME string
    CREATE_BUFFERED_IMAGE string
}

var ImageUtil_Instance *ImageUtil 

func (this *ImageUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.CommonSeps = CommonSeps_GetInstance()
    this.IIOIMAGE_POOL_NAME = "IIOIMAGE_POOL_NAME"
    this.CREATE_BUFFERED_IMAGE = "createBufferedImage"
}


func ImageUtil_GetInstance() *ImageUtil {
ImageUtil_EnsureInitialized()

        return (*ImageUtil_Instance_Access())
}


func NewImageUtil() *ImageUtil {
javaObject := new(ImageUtil)
 return JavaInit_NewImageUtil(javaObject, javaObject) }
func JavaInit_NewImageUtil(this *ImageUtil, javaSelf any) *ImageUtil {
ImageUtil_EnsureInitialized()

    
    this.initFields()
        if tryControl1 := func() (tryControl1 int) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            this.LogUtil.Put(this.CommonStrings.EXCEPTION, this, this.CommonStrings.CONSTRUCTOR, e)
                }
            }()
            this.LogUtil.PutF(this.CommonStrings.START, this, this.CommonStrings.CONSTRUCTOR)
            return
        }(); tryControl1 == 1 {
            return this
        }
    return this
}


func (this *ImageUtil) Create(width int, height int) *EclipseImage {
        var display *EclipseDisplay = BareMain_Shell.GetDisplay(); _ = display
        return NewEclipseImage(display, width, height)
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage(bufferedImageArray []*EclipseImage, percent int, scale bool) []*EclipseImage {
        var size int = len(bufferedImageArray); _ = size
        var scaledBufferedImageArray []*EclipseImage = make([]*EclipseImage, size); _ = scaledBufferedImageArray
        var bufferedImage *EclipseImage; _ = bufferedImage
        var imageData *EclipseImageData; _ = imageData
        for index := int(0); index < size; index++ {
            bufferedImage = bufferedImageArray[index]
            imageData = bufferedImage.GetImageData()
            var newWidth int = (imageData.Width * percent / 100); _ = newWidth
            var newHeight int = (imageData.Height * percent / 100); _ = newHeight
            scaledBufferedImageArray[index] = this.CreateBufferedImage5(bufferedImage, newWidth, newHeight, scale)
        }
        return scaledBufferedImageArray
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage2(bufferedImageArray []*EclipseImage, percent float32, scale bool) []*EclipseImage {
        var size int = len(bufferedImageArray); _ = size
        var scaledBufferedImageArray []*EclipseImage = make([]*EclipseImage, size); _ = scaledBufferedImageArray
        var bufferedImage *EclipseImage; _ = bufferedImage
        var imageData *EclipseImageData; _ = imageData
        for index := int(0); index < size; index++ {
            bufferedImage = bufferedImageArray[index]
            imageData = bufferedImage.GetImageData()
            var newWidth int = int((float32(imageData.Width) * percent)); _ = newWidth
            var newHeight int = int((float32(imageData.Height) * percent)); _ = newHeight
            scaledBufferedImageArray[index] = this.CreateBufferedImage5(bufferedImage, newWidth, newHeight, scale)
        }
        return scaledBufferedImageArray
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage3(bufferedImageArray []*EclipseImage, width int, height int, scale bool) []*EclipseImage {
        var size int = len(bufferedImageArray); _ = size
        var scaledBufferedImageArray []*EclipseImage = make([]*EclipseImage, size); _ = scaledBufferedImageArray
        for index := int(0); index < size; index++ {
            scaledBufferedImageArray[index] = this.CreateBufferedImage5(bufferedImageArray[index], width, height, scale)
        }
        return scaledBufferedImageArray
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage4(bufferedImage *EclipseImage, newWidth int, newHeight int) *EclipseImage {
        return this.CreateBufferedImage5(bufferedImage, newWidth, newHeight, true)
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage5(bufferedImage *EclipseImage, newWidth int, newHeight int, scale bool) *EclipseImage {
        return this.CreateBufferedImage6(bufferedImage, newWidth, newHeight, scale, false)
}


// throws Exception
func (this *ImageUtil) CreateBufferedImage6(bufferedImage *EclipseImage, newWidth int, newHeight int, scale bool, allowTranslate bool) *EclipseImage {
        var imageData *EclipseImageData = bufferedImage.GetImageData(); _ = imageData
        var width float32 = float32(imageData.Width); _ = width
        var height float32 = float32(imageData.Height); _ = height
        var d_newWidth float32 = float32(newWidth); _ = d_newWidth
        var d_newHeight float32 = float32(newHeight); _ = d_newHeight
        var widthRatio float32 = d_newWidth / width; _ = widthRatio
        var heightRatio float32 = d_newHeight / height; _ = heightRatio
        var ratioX float32 = 1.0; _ = ratioX
        var ratioY float32 = 1.0; _ = ratioY
        if scale {
            ratioX = widthRatio
            ratioY = heightRatio
        }
        this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Appendfloat(width).Append(this.CommonSeps.FORWARD_SLASH).Appendfloat(height).Append(this.CommonSeps.COLON).Appendint(newWidth).Append(this.CommonSeps.FORWARD_SLASH).Appendint(newHeight).Append(this.CommonSeps.COLON).Appendfloat(widthRatio).Append(this.CommonSeps.FORWARD_SLASH).Appendfloat(heightRatio)), this, this.CREATE_BUFFERED_IMAGE)
        var dx float32 = 0.0; _ = dx
        var dy float32 = 0.0; _ = dy
        if !scale && allowTranslate {
            dx = (float32(newWidth) - width) / 2.0
            dy = (float32(newHeight) - height) / 2.0
            this.LogUtil.PutF(JavaDesktopString(NewStringMaker().Append("Translate dx: ").Appendfloat(dx).Append(" dy: ").Appendfloat(dy)), this, this.CREATE_BUFFERED_IMAGE)
        }
        var newBufferedImage *EclipseImage = NewEclipseImage(BareMain_Shell.GetDisplay(), newWidth, newHeight); _ = newBufferedImage
        var gc *EclipseGC = NewEclipseGC(newBufferedImage); _ = gc
        var affineTransform *EclipseTransform = NewEclipseTransform(gc.GetDevice()); _ = affineTransform
        affineTransform.Scale(ratioX, ratioY)
        affineTransform.Translate(dx, dy)
        gc.SetTransform(affineTransform)
        gc.SetAntialias(EclipseSWT_ON)
        gc.SetInterpolation(EclipseSWT_HIGH)
        gc.DrawImage(bufferedImage, 0, 0, bufferedImage.GetBounds().Width, bufferedImage.GetBounds().Height, 0, 0, newWidth, newHeight)
        gc.Dispose()
        return newBufferedImage
}


func (this *ImageUtil) DrawTransformedImage(image *EclipseImage, parent IEclipseComposite, dx int, dy int, width int, height int) IEclipseCanvas {
parent = JavaDesktopDynamic(parent)

        var imageCanvas IEclipseCanvas = NewEclipseCanvas(parent, EclipseSWT_NONE); _ = imageCanvas
        imageCanvas.AddPaintListener(NewImageUtil_Anonymous1(this, image, dx, dy, width, height))
        return imageCanvas
}


func (this *ImageUtil) ToString(bufferedImage *EclipseImage) string {
        var commonLabels *CommonLabels = CommonLabels_GetInstance(); _ = commonLabels
        var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
        var imageData *EclipseImageData = bufferedImage.GetImageData(); _ = imageData
        stringBuffer.Append(" org.eclipse.swt.graphics.Image: ")
        stringBuffer.Append(commonLabels.WIDTH_LABEL)
        stringBuffer.Appendint(imageData.Width)
        stringBuffer.Append(commonLabels.HEIGHT_LABEL)
        stringBuffer.Appendint(imageData.Height)
        stringBuffer.Append(" Type: ")
        stringBuffer.Appendint(imageData.Type)
        return JavaDesktopString(stringBuffer)
}

// Java anonymous class body: new EclipsePaintListener() { ... }
type ImageUtil_Anonymous1 struct {
    Outer *ImageUtil
    jcapture_image *EclipseImage
    jcapture_dx int
    jcapture_dy int
    jcapture_width int
    jcapture_height int
}

func NewImageUtil_Anonymous1(outer *ImageUtil, jcapture_image *EclipseImage, jcapture_dx int, jcapture_dy int, jcapture_width int, jcapture_height int) *ImageUtil_Anonymous1 {
javaObject := new(ImageUtil_Anonymous1)
 return JavaInit_NewImageUtil_Anonymous1(javaObject, javaObject, outer, jcapture_image, jcapture_dx, jcapture_dy, jcapture_width, jcapture_height) }
func JavaInit_NewImageUtil_Anonymous1(this *ImageUtil_Anonymous1, javaSelf any, outer *ImageUtil, jcapture_image *EclipseImage, jcapture_dx int, jcapture_dy int, jcapture_width int, jcapture_height int) *ImageUtil_Anonymous1 {
ImageUtil_EnsureInitialized()

    
    this.Outer = outer
    this.jcapture_image = jcapture_image
    this.jcapture_dx = jcapture_dx
    this.jcapture_dy = jcapture_dy
    this.jcapture_width = jcapture_width
    this.jcapture_height = jcapture_height
    return this
}

        func (jself *ImageUtil_Anonymous1) PaintControl(event *EclipsePaintEvent) {
            this := jself.Outer
            _ = this
            image := jself.jcapture_image
            _ = image
            dx := jself.jcapture_dx
            _ = dx
            dy := jself.jcapture_dy
            _ = dy
            width := jself.jcapture_width
            _ = width
            height := jself.jcapture_height
            _ = height
                var gc *EclipseGC = event.Gc; _ = gc
                var affineTransform *EclipseTransform = NewEclipseTransform(gc.GetDevice()); _ = affineTransform
                affineTransform.Translate(float32(dx), float32(dy))
                gc.SetAntialias(EclipseSWT_ON)
                gc.SetInterpolation(EclipseSWT_HIGH)
                gc.DrawImage(image, 0, 0, image.GetBounds().Width, image.GetBounds().Height, 0, 0, width, height)
        }

var ImageUtil_classInit JavaClassInit
func ImageUtil_EnsureInitialized() {
ImageUtil_classInit.Ensure(func() {
ImageUtil_Instance = NewImageUtil()
})
}
func ImageUtil_Instance_Access() **ImageUtil { ImageUtil_EnsureInitialized(); return &ImageUtil_Instance }
