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

type ImageRotationUtil struct {
    ImageSwtRotationUtil *ImageSwtRotationUtil
    Features *Features
}

var ImageRotationUtil_Instance *ImageRotationUtil 

func (this *ImageRotationUtil) initFields() {
    this.ImageSwtRotationUtil = ImageSwtRotationUtil_GetInstance()
    this.Features = Features_GetInstance()
}


func ImageRotationUtil_GetInstance() *ImageRotationUtil {
ImageRotationUtil_EnsureInitialized()

        return (*ImageRotationUtil_Instance_Access())
}


func NewImageRotationUtil() *ImageRotationUtil {
javaObject := new(ImageRotationUtil)
 return JavaInit_NewImageRotationUtil(javaObject, javaObject) }
func JavaInit_NewImageRotationUtil(this *ImageRotationUtil, javaSelf any) *ImageRotationUtil {
ImageRotationUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *ImageRotationUtil) RotateImage(originalImage IImage, image IImage, totalAngle int) {
originalImage = JavaDesktopDynamic(originalImage)

image = JavaDesktopDynamic(image)

        var originalImage2 IImage = originalImage; _ = originalImage2
        if this.Features.IsFeature(OpenGLFeatureFactory_GetInstance().OPENGL) {
            if image.GetType() >= OpenGLESImage_TYPE {
                var openGLESImage IOpenGLESImage = SwtOpenGLESImageBridge_GetOpenGLESImage(image); _ = openGLESImage
                openGLESImage.OpenGLESImage_().OpenGLESImageProperties.Angle = totalAngle
                return
            } else {
                PreLogUtil_Put("OpenGL but image is: " + JavaDesktopString(image) + " type: " + JavaDesktopString(image.GetType()), this, "rotateImage")
            }
        }
        var originalSwtImage *EclipseImage = (func() *EclipseImage { value := any(originalImage2.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()); _ = originalSwtImage
        var gc *EclipseGC = nil; _ = gc
        var copySwtImage *EclipseImage = nil; _ = copySwtImage
        if image.IsMutable() {
            var swtImage *SwtMutableImage = func() *SwtMutableImage { value := any(image); if value == nil { var zero *SwtMutableImage; return zero }; return value.(*SwtMutableImage) }(); _ = swtImage
            copySwtImage = func() *EclipseImage { value := any(swtImage.GetImage()); if value == nil { var zero *EclipseImage; return zero }; return value.(*EclipseImage) }()
            gc = swtImage.GetGc()
            this.ImageSwtRotationUtil.RotateImage(originalSwtImage, copySwtImage, gc, totalAngle)
        } else {
            PreLogUtil_Put("No rotation for: " + JavaDesktopString(image), this, "rotateImage")
        }
}


// throws Exception
func (this *ImageRotationUtil) CreateRotatedImage(originalImage IImage, rotationInDegrees int) IImage {
originalImage = JavaDesktopDynamic(originalImage)

        return originalImage
}

var ImageRotationUtil_classInit JavaClassInit
func ImageRotationUtil_EnsureInitialized() {
ImageRotationUtil_classInit.Ensure(func() {
ImageRotationUtil_Instance = NewImageRotationUtil()
})
}
func ImageRotationUtil_Instance_Access() **ImageRotationUtil { ImageRotationUtil_EnsureInitialized(); return &ImageRotationUtil_Instance }
