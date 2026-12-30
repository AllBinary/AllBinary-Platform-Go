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

type ImageAnimation struct {
javaDesktopSelf any

    IndexedAnimation
    Image IImage
    Anchor int
}

// The Java class ImageAnimation has subclasses so its variables are this interface
type IImageAnimation interface {
    IIndexedAnimation
    ImageAnimation_() *ImageAnimation
    GetAnimationSize() int
    NextFrame()
    PreviousFrame()
    SetFrame(index int)
    GetFrame() int
    GetSize() int
    SetSequence(sequence []int)
    GetSequence() []int
    PaintXY(graphics IGraphics, x int, y int)
    GetImage() IImage
    Close()
    Finalize()
}

func (this *ImageAnimation) ImageAnimation_() *ImageAnimation {
    return this
}


func (this *ImageAnimation) initFields() {
    
    this.Anchor = (*Anchor_TOP_LEFT_Access())
}


func NewImageAnimation(image IImage, animationBehavior IAnimationBehavior) *ImageAnimation {
image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(ImageAnimation)
 return JavaInit_NewImageAnimation(javaObject, javaObject, image, animationBehavior) }
func JavaInit_NewImageAnimation(this *ImageAnimation, javaSelf any, image IImage, animationBehavior IAnimationBehavior) *ImageAnimation {
this.javaDesktopSelf = javaSelf

image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewIndexedAnimation(&this.IndexedAnimation, javaSelf, animationBehavior)
        this.initFields()
        this.Image = image
    return this
}


// throws Exception
func (this *ImageAnimation) GetAnimationSize() int {
        return JavaDesktopDynamic[IImageAnimation](this).GetSize()
}


func (this *ImageAnimation) NextFrame() {
}


func (this *ImageAnimation) PreviousFrame() {
}


func (this *ImageAnimation) SetFrame(index int) {
}


func (this *ImageAnimation) GetFrame() int {
        return 0
}


func (this *ImageAnimation) GetSize() int {
        return 1
}


func (this *ImageAnimation) SetSequence(sequence []int) {
}


func (this *ImageAnimation) GetSequence() []int {
        return PrimitiveIntUtil_GetArrayInstance()
}


func (this *ImageAnimation) PaintXY(graphics IGraphics, x int, y int) {
graphics = JavaDesktopDynamic(graphics)

        graphics.DrawImage(this.Image, x, y, this.Anchor)
}


func (this *ImageAnimation) GetImage() IImage {
        return this.Image
}


// throws Exception
func (this *ImageAnimation) Close() {
        DisposalUtil_GetInstance().DisposeImage(this.Image)
}


// throws Throwable
func (this *ImageAnimation) Finalize() {
        DisposalUtil_GetInstance().DisposeImage(this.Image)
}

func (this *ImageAnimation) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ImageAnimation) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
