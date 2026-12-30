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

type AllBinaryAdjustedSpriteRotationAnimation struct {
    AllBinarySpriteRotationAnimation
    Dx int
    Dy int
}


func (this *AllBinaryAdjustedSpriteRotationAnimation) initFields() {
    
    
}


func NewAllBinaryAdjustedSpriteRotationAnimation(sprite ISprite, image IImage, dx int, dy int, animationBehavior IAnimationBehavior) *AllBinaryAdjustedSpriteRotationAnimation {
sprite = JavaDesktopDynamic(sprite)

image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

javaObject := new(AllBinaryAdjustedSpriteRotationAnimation)
 return JavaInit_NewAllBinaryAdjustedSpriteRotationAnimation(javaObject, javaObject, sprite, image, dx, dy, animationBehavior) }
func JavaInit_NewAllBinaryAdjustedSpriteRotationAnimation(this *AllBinaryAdjustedSpriteRotationAnimation, javaSelf any, sprite ISprite, image IImage, dx int, dy int, animationBehavior IAnimationBehavior) *AllBinaryAdjustedSpriteRotationAnimation {
sprite = JavaDesktopDynamic(sprite)

image = JavaDesktopDynamic(image)

animationBehavior = JavaDesktopDynamic(animationBehavior)

    
        JavaInit_NewAllBinarySpriteRotationAnimation(&this.AllBinarySpriteRotationAnimation, javaSelf, sprite, image, animationBehavior)
        this.initFields()
        this.Dx = dx
        this.Dy = dy
    return this
}


func (this *AllBinaryAdjustedSpriteRotationAnimation) PaintXY(g IGraphics, x int, y int) {
g = JavaDesktopDynamic(g)

        this.Sprite.SetPosition(x + this.Dx, y + this.Dy)
        this.Paint(g)
}
