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

type IconLayer struct {
    AllBinaryLayer
    AnimationInterface IAnimation
}

var IconLayer_NULL_ICON_LAYER *IconLayer 

func (this *IconLayer) initFields() {
    
}


func NewIconLayer(animationInterface IAnimation, width int, height int) *IconLayer {
animationInterface = JavaDesktopDynamic(animationInterface)

javaObject := new(IconLayer)
 return JavaInit_NewIconLayer(javaObject, javaObject, animationInterface, width, height) }
func JavaInit_NewIconLayer(this *IconLayer, javaSelf any, animationInterface IAnimation, width int, height int) *IconLayer {
animationInterface = JavaDesktopDynamic(animationInterface)

IconLayer_EnsureInitialized()

    
        JavaInit_NewAllBinaryLayer(&this.AllBinaryLayer, javaSelf, StringUtil_GetInstance().EMPTY_STRING, NewRectangle(PointFactory_GetInstance().ZERO_ZERO, width, height), ViewPosition_GetInstanceD())
        this.initFields()
        this.AnimationInterface = animationInterface
    return this
}


func (this *IconLayer) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.AnimationInterface.PaintXY(graphics, this.X, this.Y)
}


func (this *IconLayer) PaintThreed(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.AnimationInterface.PaintThreedXYZ(graphics, this.X, this.Y, this.Z)
}


func (this *IconLayer) GetAnimationInterface() IAnimation {
        return this.AnimationInterface
}

var IconLayer_classInit JavaClassInit
func IconLayer_EnsureInitialized() {
IconLayer_classInit.Ensure(func() {
IconLayer_NULL_ICON_LAYER = NewIconLayer(NullAnimationFactory_GetFactoryInstance().GetInstance(0), 0, 0)
})
}
func IconLayer_NULL_ICON_LAYER_Access() **IconLayer { IconLayer_EnsureInitialized(); return &IconLayer_NULL_ICON_LAYER }
