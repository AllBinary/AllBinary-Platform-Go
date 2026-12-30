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

type BottomToTopImageAnimationFactory struct {
    BaseImageAnimationFactory
}



func NewBottomToTopImageAnimationFactory(image IImage, animationBehaviorFactory IAnimationBehaviorFactory) *BottomToTopImageAnimationFactory {
image = JavaDesktopDynamic(image)

animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

javaObject := new(BottomToTopImageAnimationFactory)
 return JavaInit_NewBottomToTopImageAnimationFactory(javaObject, javaObject, image, animationBehaviorFactory) }
func JavaInit_NewBottomToTopImageAnimationFactory(this *BottomToTopImageAnimationFactory, javaSelf any, image IImage, animationBehaviorFactory IAnimationBehaviorFactory) *BottomToTopImageAnimationFactory {
image = JavaDesktopDynamic(image)

animationBehaviorFactory = JavaDesktopDynamic(animationBehaviorFactory)

    
        JavaInit_NewBaseImageAnimationFactory(&this.BaseImageAnimationFactory, javaSelf, image, PrimitiveIntUtil_GetArrayInstance(), image.GetWidth(), image.GetHeight(), 0, 0, animationBehaviorFactory)
    return this
}


// throws Exception
func (this *BottomToTopImageAnimationFactory) GetInstance(instanceId int) IAnimation {
        var scaledImage IImage = this.AnimationFactoryImageScaleUtil.CreateImage(this.GetImage(), this.AnimationFactoryInitializationVisitor.Width, this.AnimationFactoryInitializationVisitor.Height, this.ScaleProperties.ScaleWidth, this.ScaleProperties.ScaleHeight); _ = scaledImage
        return NewBottomToTopImageAnimation(scaledImage, this.AnimationBehaviorFactory.GetOrCreateInstance())
}
