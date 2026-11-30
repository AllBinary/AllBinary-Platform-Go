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

type ImageScaleUtil struct {
    PlaynUtil *HTMLPlaynUtil
}

var ImageScaleUtil_Instance *ImageScaleUtil = NewImageScaleUtil()

func (this *ImageScaleUtil) initFields() {
    this.PlaynUtil = HTMLPlaynUtil_GetInstance()
}


func ImageScaleUtil_GetInstance() *ImageScaleUtil {
        return ImageScaleUtil_Instance
}


func NewImageScaleUtil() *ImageScaleUtil {
    this := &ImageScaleUtil{}
    this.initFields()
    return this
}


// throws Exception
func (this *ImageScaleUtil) CreateImage2(imageCache IImageCache, originalImage IImage, scaleNominatorX float32, scaleDenominatorX float32, scaleNominatorY float32, scaleDenominatorY float32, cached bool) IImage {
        return this.CreateImage3(imageCache, originalImage, scaleNominatorX, scaleDenominatorX, scaleNominatorY, scaleDenominatorY, cached, true)
}


// throws Exception
func (this *ImageScaleUtil) CreateImage3(imageCache IImageCache, originalImage IImage, scaleNominatorX float32, scaleDenominatorX float32, scaleNominatorY float32, scaleDenominatorY float32, cached bool, mutable bool) IImage {
        var scaleX float32 = scaleNominatorX / scaleDenominatorX; _ = scaleX
        var scaleY float32 = scaleNominatorY / scaleDenominatorY; _ = scaleY
        return this.CreateImage(imageCache, originalImage, scaleX, scaleY, cached)
}


// throws Exception
func (this *ImageScaleUtil) CreateImage(imageCache IImageCache, originalImage IImage, scaleX float32, scaleY float32, cached bool) IImage {
        return this.CreateImageInternal(originalImage, scaleX, scaleY)
}


// throws Exception
func (this *ImageScaleUtil) CreateImageInternal(originalImage IImage, scaleX float32, scaleY float32) IImage {
        var image IImage = ImageCreationUtil_GetInstance().CreateImageWH(int((float32(originalImage.GetWidth()) * scaleX)), int((float32(originalImage.GetHeight()) * scaleY))); _ = image
        if image.IsMutable() {
            var originalPlayNImage ICoreImage = nil; _ = originalPlayNImage
            if originalImage.IsMutable() {
                var originalHTMLImage *PlaynMutableImage = func() *PlaynMutableImage { value := any(originalImage); if value == nil { var zero *PlaynMutableImage; return zero }; return value.(*PlaynMutableImage) }(); _ = originalHTMLImage
                originalPlayNImage = func() ICoreImage { value := any(originalHTMLImage.GetImage()); if value == nil { var zero ICoreImage; return zero }; return value.(ICoreImage) }()
            } else {
                var originalHTMLImage *PlaynImmutableImage = func() *PlaynImmutableImage { value := any(originalImage); if value == nil { var zero *PlaynImmutableImage; return zero }; return value.(*PlaynImmutableImage) }(); _ = originalHTMLImage
                originalPlayNImage = func() ICoreImage { value := any(originalHTMLImage.GetImage()); if value == nil { var zero ICoreImage; return zero }; return value.(ICoreImage) }()
            }
            var htmlImage *PlaynMutableImage = func() *PlaynMutableImage { value := any(image); if value == nil { var zero *PlaynMutableImage; return zero }; return value.(*PlaynMutableImage) }(); _ = htmlImage
            var canvasImage IImageImpl = func() IImageImpl { value := any(htmlImage.GetImage()); if value == nil { var zero IImageImpl; return zero }; return value.(IImageImpl) }(); _ = canvasImage
            var canvas ICanvas = this.PlaynUtil.GetCanvas(canvasImage); _ = canvas
            canvas.DrawScale(originalPlayNImage, 0, 0, image.GetWidth(), image.GetHeight(), 0, 0, originalImage.GetWidth(), originalImage.GetHeight())
            return image
        } else {
            panic(errors.New(fmt.Sprint("Not Mutable")))
        }
    panic("unreachable")
}

