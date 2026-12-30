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

type ImageSwtRotationUtil struct {
    LogUtil *LogUtil
    CommonStrings *CommonStrings
    ImageUtil *ImageUtil
    GameFeatureFactory *GameFeatureFactory
    Features *Features
    NO_COPY string
}

var ImageSwtRotationUtil_Instance *ImageSwtRotationUtil 

func (this *ImageSwtRotationUtil) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    this.CommonStrings = CommonStrings_GetInstance()
    this.ImageUtil = ImageUtil_GetInstance()
    this.GameFeatureFactory = GameFeatureFactory_GetInstance()
    this.Features = Features_GetInstance()
    this.NO_COPY = "SWT should not copy images after initial loading as the alpha is not honored"
}


func ImageSwtRotationUtil_GetInstance() *ImageSwtRotationUtil {
ImageSwtRotationUtil_EnsureInitialized()

        return (*ImageSwtRotationUtil_Instance_Access())
}


func NewImageSwtRotationUtil() *ImageSwtRotationUtil {
javaObject := new(ImageSwtRotationUtil)
 return JavaInit_NewImageSwtRotationUtil(javaObject, javaObject) }
func JavaInit_NewImageSwtRotationUtil(this *ImageSwtRotationUtil, javaSelf any) *ImageSwtRotationUtil {
ImageSwtRotationUtil_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *ImageSwtRotationUtil) GetRotatedImage(bufferedImage *EclipseImage, totalAngle int) *EclipseImage {
        if !this.Features.IsFeature(this.GameFeatureFactory.POST_IMAGE_LOADING_MODIFICATION) {
            this.LogUtil.PutF(this.NO_COPY, this, this.CommonStrings.CONSTRUCTOR)
            return bufferedImage
        }
        return bufferedImage
}


func (this *ImageSwtRotationUtil) GetRotatedImage2(bufferedImage *EclipseImage, newBufferedImage *EclipseImage, gc *EclipseGC, angle float32) *EclipseImage {
        if !this.Features.IsFeature(this.GameFeatureFactory.POST_IMAGE_LOADING_MODIFICATION) {
            this.LogUtil.PutF(this.NO_COPY, this, this.CommonStrings.CONSTRUCTOR)
            return bufferedImage
        }
        return bufferedImage
}


func (this *ImageSwtRotationUtil) RotateImage(originalSwtImage *EclipseImage, newSwtImage *EclipseImage, gc *EclipseGC, totalAngle int) *EclipseImage {
        return this.GetRotatedImage2(originalSwtImage, newSwtImage, gc, float32(totalAngle))
}


func (this *ImageSwtRotationUtil) GetRotatedImageSWT(bufferedImage *EclipseImage, newSwtImage *EclipseImage, gc *EclipseGC, totalAngle int) *EclipseImage {
        return this.GetRotatedImage2(bufferedImage, newSwtImage, gc, float32(totalAngle))
}


func (this *ImageSwtRotationUtil) GetRotatedImages(bufferedImage *EclipseImage, numberOfFrames int, totalAngle int) []*EclipseImage {
        var bufferedImageArray []*EclipseImage = make([]*EclipseImage, numberOfFrames); _ = bufferedImageArray
        var angle int; _ = angle
        var size int = len(bufferedImageArray); _ = size
        for index := int(0); index < size; index++ {
            angle = (totalAngle / size) * index
            bufferedImageArray[index] = this.GetRotatedImage(bufferedImage, angle)
        }
        return bufferedImageArray
}


func (this *ImageSwtRotationUtil) CreateSpriteImage(bufferedImageArray []*EclipseImage) *EclipseImage {
        var columns int = 9; _ = columns
        var rows int = 0; _ = rows
        var size int = len(bufferedImageArray); _ = size
        if size < columns {
            columns = size
        }
        rows = (size / columns)
        if size % columns != 0 {
            rows++
        }
        var firstBufferedImage *EclipseImage = bufferedImageArray[0]; _ = firstBufferedImage
        var imageData *EclipseImageData = firstBufferedImage.GetImageData(); _ = imageData
        var bufferedImage *EclipseImage = this.ImageUtil.Create(imageData.Width * columns, imageData.Height * rows); _ = bufferedImage
        var gc *EclipseGC = NewEclipseGC(bufferedImage); _ = gc
        gc.SetAntialias(EclipseSWT_ON)
        gc.SetInterpolation(EclipseSWT_HIGH)
        var columnIndex int = 0; _ = columnIndex
        var rowIndex int = 0; _ = rowIndex
        var nextBufferedImage *EclipseImage; _ = nextBufferedImage
        for index := int(0); index < size; index++ {
            if index / 9 != 0 && index % 9 == 0 {
                rowIndex++
                columnIndex = 0
            }
            nextBufferedImage = bufferedImageArray[index]
            imageData = nextBufferedImage.GetImageData()
            gc.DrawImage(bufferedImage, 0, 0, bufferedImage.GetBounds().Width, bufferedImage.GetBounds().Height, imageData.Width * columnIndex, imageData.Height * rowIndex, imageData.Width, imageData.Height)
            columnIndex++
        }
        gc.Dispose()
        return bufferedImage
}

var ImageSwtRotationUtil_classInit JavaClassInit
func ImageSwtRotationUtil_EnsureInitialized() {
ImageSwtRotationUtil_classInit.Ensure(func() {
ImageSwtRotationUtil_Instance = NewImageSwtRotationUtil()
})
}
func ImageSwtRotationUtil_Instance_Access() **ImageSwtRotationUtil { ImageSwtRotationUtil_EnsureInitialized(); return &ImageSwtRotationUtil_Instance }
