/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2022 AllBinary 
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

type ImageModifierUtil struct {
    LogUtil *LogUtil
    ImageCopyUtil *ImageCopyUtil
    Features *Features
}

var ImageModifierUtil_Instance *ImageModifierUtil 

func (this *ImageModifierUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.ImageCopyUtil = ImageCopyUtil_GetInstance()
    this.Features = Features_GetInstance()
}

func NewImageModifierUtil() *ImageModifierUtil {
javaObject := new(ImageModifierUtil)
 return JavaInit_NewImageModifierUtil(javaObject, javaObject) }
func JavaInit_NewImageModifierUtil(this *ImageModifierUtil, javaSelf any) *ImageModifierUtil {
ImageModifierUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func ImageModifierUtil_GetInstanceOrCreate() *ImageModifierUtil {
ImageModifierUtil_EnsureInitialized()

        return (*ImageModifierUtil_Instance_Access())
}


func (this *ImageModifierUtil) SetBasicColorP(basicColor *BasicColor) {
}


func (this *ImageModifierUtil) SetColor(unusedOriginalImage IImage, image IImage, imageIndex int, basicColor *BasicColor) {
unusedOriginalImage = JavaDesktopDynamic(unusedOriginalImage)

image = JavaDesktopDynamic(image)

        var newBufferedImage *EclipseImage; _ = newBufferedImage
        if image.IsMutable() {
            var swtImage *SwtMutableImage = func() *SwtMutableImage { value := any(image); if value == nil { var zero *SwtMutableImage; return zero }; return value.(*SwtMutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        } else {
            var swtImage *SwtImmutableImage = func() *SwtImmutableImage { value := any(image); if value == nil { var zero *SwtImmutableImage; return zero }; return value.(*SwtImmutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        }
        var r int16 = basicColor.Red; _ = r
        var g int16 = basicColor.Green; _ = g
        var b int16 = basicColor.Blue; _ = b
        var imageData *EclipseImageData = newBufferedImage.GetImageData(); _ = imageData
        if imageData.Depth == 24 {
            var width int = imageData.Width; _ = width
            var height int = imageData.Height; _ = height
            var bytesPerPixel int = imageData.Depth / Byte_SIZE; _ = bytesPerPixel
            var rx int; _ = rx
            var gx int; _ = gx
            var bx int; _ = bx
            var index3 int; _ = index3
            for index := int(0); index < width; index++ {
                for index2 := int(0); index2 < height; index2++ {
                    index3 = (index2 * imageData.BytesPerLine) + (index * bytesPerPixel)
                    rx = (int(imageData.Data[index3]) & 0xFF) << 16
                    gx = (int(imageData.Data[index3 + 1]) & 0xFF) << 8
                    bx = (int(imageData.Data[index3 + 2]) & 0xFF)
                    if rx != 0 || gx != 0 || bx != 0 {
                        imageData.Data[index3] = int8(r)
                        imageData.Data[index3 + 1] = int8(g)
                        imageData.Data[index3 + 2] = int8(b)
                    }
                }
            }
        }
}


func (this *ImageModifierUtil) ChangeColor(unusedOriginalImage IImage, image IImage, imageIndex int, basicColor *BasicColor) {
unusedOriginalImage = JavaDesktopDynamic(unusedOriginalImage)

image = JavaDesktopDynamic(image)

        if this.Features.IsFeature(OpenGLFeatureFactory_GetInstance().OPENGL) {
            if image.GetType() >= OpenGLESImage_TYPE {
                var openGLESImage IOpenGLESImage = SwtOpenGLESImageBridge_GetOpenGLESImage(image); _ = openGLESImage
                openGLESImage.OpenGLESImage_().ImageProcessor = ModifierOpenGLESImageProcessor_GetInstance()
                openGLESImage.OpenGLESImage_().OpenGLESImageProperties.Redf = basicColor.GetRedComponent()
                openGLESImage.OpenGLESImage_().OpenGLESImageProperties.Greenf = basicColor.GetGreenComponent()
                openGLESImage.OpenGLESImage_().OpenGLESImageProperties.Bluef = basicColor.GetBlueComponent()
                return
            }
        }
        var newBufferedImage *EclipseImage; _ = newBufferedImage
        if image.IsMutable() {
            var swtImage *SwtMutableImage = func() *SwtMutableImage { value := any(image); if value == nil { var zero *SwtMutableImage; return zero }; return value.(*SwtMutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        } else {
            var swtImage *SwtImmutableImage = func() *SwtImmutableImage { value := any(image); if value == nil { var zero *SwtImmutableImage; return zero }; return value.(*SwtImmutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        }
        var MAX float32 = 255.0; _ = MAX
        var r float32 = (float32(basicColor.Red)) / MAX; _ = r
        var g float32 = (float32(basicColor.Green)) / MAX; _ = g
        var b float32 = (float32(basicColor.Blue)) / MAX; _ = b
        var rx int; _ = rx
        var gx int; _ = gx
        var bx int; _ = bx
        var imageData *EclipseImageData = newBufferedImage.GetImageData(); _ = imageData
        if imageData.Depth == 24 {
            var size int = len(imageData.Data); _ = size
            for index := int(0); index < size; index += 4 {
                rx = (int(imageData.Data[index]) & 0xFF) << 16
                gx = (int(imageData.Data[index + 1]) & 0xFF) << 8
                bx = (int(imageData.Data[index + 2]) & 0xFF)
                rx = int(float32(rx) * r)
                gx = int(float32(gx) * g)
                bx = int(float32(bx) * b)
                imageData.Data[index] = int8(rx)
                imageData.Data[index + 1] = int8(gx)
                imageData.Data[index + 2] = int8(bx)
            }
        }
}


func (this *ImageModifierUtil) SetAlpha(unusedOriginalImage IImage, image IImage, imageIndex int, alphaInt int) {
unusedOriginalImage = JavaDesktopDynamic(unusedOriginalImage)

image = JavaDesktopDynamic(image)

        if this.Features.IsFeature(OpenGLFeatureFactory_GetInstance().OPENGL) {
            if image.GetType() >= OpenGLESImage_TYPE {
                var openGLESImage IOpenGLESImage = SwtOpenGLESImageBridge_GetOpenGLESImage(image); _ = openGLESImage
                openGLESImage.OpenGLESImage_().ImageProcessor = ModifierOpenGLESImageProcessor_GetInstance()
                openGLESImage.OpenGLESImage_().OpenGLESImageProperties.Alphaf = (float32(alphaInt)) / 255
                return
            }
        }
        this.SetAlphaSWT(image, alphaInt)
}


func (this *ImageModifierUtil) SetAlphaSWT(image IImage, alphaInt int) {
image = JavaDesktopDynamic(image)

        var alpha int8 = int8(alphaInt); _ = alpha
        var newBufferedImage *EclipseImage; _ = newBufferedImage
        if image.IsMutable() {
            var swtImage *SwtMutableImage = func() *SwtMutableImage { value := any(image); if value == nil { var zero *SwtMutableImage; return zero }; return value.(*SwtMutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        } else {
            var swtImage *SwtImmutableImage = func() *SwtImmutableImage { value := any(image); if value == nil { var zero *SwtImmutableImage; return zero }; return value.(*SwtImmutableImage) }(); _ = swtImage
            newBufferedImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
        }
        newBufferedImage.GetImageData().Alpha = int(alpha)
}


func (this *ImageModifierUtil) GetImageArray(originalImageArray []IImage) []IImage {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 []IImage) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
            PreLogUtil_PutOE(commonStrings.EXCEPTION, this, "getImageArray", e)
            tryControl1, tryResult1 = 1, originalImageArray; return
                }
            }()
            var newImageArray []IImage = make([]IImage, len(originalImageArray)); _ = newImageArray
            var size int = len(newImageArray); _ = size
            var originalImage IImage; _ = originalImage
            for index := int(0); index < size; index++ {
                originalImage = originalImageArray[index]
                var image IImage = this.ImageCopyUtil.CreateImage(originalImage); _ = image
                newImageArray[index] = image
            }
            tryControl1, tryResult1 = 1, newImageArray; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
    panic("unreachable")
}


func (this *ImageModifierUtil) HandleImage(imageArray []IImage, index int, image IImage) {
image = JavaDesktopDynamic(image)

}


func (this *ImageModifierUtil) Reset() {
}

var ImageModifierUtil_classInit JavaClassInit
func ImageModifierUtil_EnsureInitialized() {
ImageModifierUtil_classInit.Ensure(func() {
ImageModifierUtil_Instance = NewImageModifierUtil()
})
}
func ImageModifierUtil_Instance_Access() **ImageModifierUtil { ImageModifierUtil_EnsureInitialized(); return &ImageModifierUtil_Instance }
