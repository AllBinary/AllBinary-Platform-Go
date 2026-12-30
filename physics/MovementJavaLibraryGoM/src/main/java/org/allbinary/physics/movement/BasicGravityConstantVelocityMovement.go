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

type BasicGravityConstantVelocityMovement struct {
    BasicConstantVelocityMovement
    GravityUtil *GravityUtil
}


func (this *BasicGravityConstantVelocityMovement) initFields() {
    this.GravityUtil = GravityUtil_GetInstance()
}


func NewBasicGravityConstantVelocityMovement(speedBasicDecimal *BasicDecimal) *BasicGravityConstantVelocityMovement {
javaObject := new(BasicGravityConstantVelocityMovement)
 return JavaInit_NewBasicGravityConstantVelocityMovement(javaObject, javaObject, speedBasicDecimal) }
func JavaInit_NewBasicGravityConstantVelocityMovement(this *BasicGravityConstantVelocityMovement, javaSelf any, speedBasicDecimal *BasicDecimal) *BasicGravityConstantVelocityMovement {
    
        JavaInit_NewBasicConstantVelocityMovement(&this.BasicConstantVelocityMovement, javaSelf, speedBasicDecimal, NewVelocityProperties(int(speedBasicDecimal.GetUnscaled()), int(speedBasicDecimal.GetUnscaled())))
        this.initFields()
    return this
}


// throws Exception
func (this *BasicGravityConstantVelocityMovement) Process(layer IAllBinaryGameLayer) {
layer = JavaDesktopDynamic(layer)

        this.BasicConstantVelocityMovement.Process(layer)
        this.GravityUtil.Process(this.GetVelocityProperties(), this.GravityUtil.GAME_GRAVITY_VELOCITY)
}
