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

type AllBinaryNoVibration struct {
    AllBinaryVibrationME
}

var AllBinaryNoVibration_NO_VIBRATION IAllBinaryVibrationME 

func NewAllBinaryNoVibration() *AllBinaryNoVibration {
javaObject := new(AllBinaryNoVibration)
 return JavaInit_NewAllBinaryNoVibration(javaObject, javaObject) }
func JavaInit_NewAllBinaryNoVibration(this *AllBinaryNoVibration, javaSelf any) *AllBinaryNoVibration {
AllBinaryNoVibration_EnsureInitialized()

    
    JavaInit_NewAllBinaryVibrationME(&this.AllBinaryVibrationME, javaSelf)
    return this
}


func (this *AllBinaryNoVibration) Vibrate(duration int, type_ int, volume int) {
}

var AllBinaryNoVibration_classInit JavaClassInit
func AllBinaryNoVibration_EnsureInitialized() {
AllBinaryNoVibration_classInit.Ensure(func() {
AllBinaryNoVibration_NO_VIBRATION = NewAllBinaryNoVibration()
})
}
func AllBinaryNoVibration_NO_VIBRATION_Access() *IAllBinaryVibrationME { AllBinaryNoVibration_EnsureInitialized(); return &AllBinaryNoVibration_NO_VIBRATION }
