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

type DragVelocityBehavior struct {
    VelocityBehaviorBase
}

var DragVelocityBehavior_Instance *DragVelocityBehavior 

func NewDragVelocityBehavior() *DragVelocityBehavior {
javaObject := new(DragVelocityBehavior)
 return JavaInit_NewDragVelocityBehavior(javaObject, javaObject) }
func JavaInit_NewDragVelocityBehavior(this *DragVelocityBehavior, javaSelf any) *DragVelocityBehavior {
DragVelocityBehavior_EnsureInitialized()

    
    JavaInit_NewVelocityBehaviorBase(&this.VelocityBehaviorBase, javaSelf)
    return this
}


func (this *DragVelocityBehavior) Reduce(velocityProperties IBasicVelocityProperties, nominator int, denominator int) {
velocityProperties = JavaDesktopDynamic(velocityProperties)

        if velocityProperties.GetVelocityXBasicDecimalP().GetUnscaled() != 0 {
            var basicDecimal *BasicDecimal = velocityProperties.GetVelocityXBasicDecimalP(); _ = basicDecimal
            basicDecimal.Multiplyint(nominator)
            basicDecimal.Divideint(denominator)
        }
        if velocityProperties.GetVelocityYBasicDecimalP().GetUnscaled() != 0 {
            var basicDecimal *BasicDecimal = velocityProperties.GetVelocityYBasicDecimalP(); _ = basicDecimal
            basicDecimal.Multiplyint(nominator)
            basicDecimal.Divideint(denominator)
        }
}


func (this *DragVelocityBehavior) ReduceX(velocityProperties IBasicVelocityProperties, nominator int, denominator int) {
velocityProperties = JavaDesktopDynamic(velocityProperties)

        var basicDecimal *BasicDecimal = velocityProperties.GetVelocityXBasicDecimalP(); _ = basicDecimal
        if basicDecimal.GetUnscaled() != 0 {
            basicDecimal.Multiplyint(nominator)
            basicDecimal.Divideint(denominator)
        }
}


func (this *DragVelocityBehavior) ReduceY(velocityProperties IBasicVelocityProperties, nominator int, denominator int) {
velocityProperties = JavaDesktopDynamic(velocityProperties)

        if velocityProperties.GetVelocityYBasicDecimalP().GetUnscaled() != 0 {
            var basicDecimal *BasicDecimal = velocityProperties.GetVelocityYBasicDecimalP(); _ = basicDecimal
            basicDecimal.Multiplyint(nominator)
            basicDecimal.Divideint(denominator)
        }
}

var DragVelocityBehavior_classInit JavaClassInit
func DragVelocityBehavior_EnsureInitialized() {
DragVelocityBehavior_classInit.Ensure(func() {
DragVelocityBehavior_Instance = NewDragVelocityBehavior()
})
}
func DragVelocityBehavior_Instance_Access() **DragVelocityBehavior { DragVelocityBehavior_EnsureInitialized(); return &DragVelocityBehavior_Instance }
