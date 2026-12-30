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

type AllBinaryVibrationME struct {
javaDesktopSelf any

}

// The Java class AllBinaryVibrationME has subclasses so its variables are this interface
type IAllBinaryVibrationME interface {
    AllBinaryVibrationME_() *AllBinaryVibrationME
    Vibrate(duration int, type_ int, volume int)
}

func (this *AllBinaryVibrationME) AllBinaryVibrationME_() *AllBinaryVibrationME {
    return this
}


func NewAllBinaryVibrationME() *AllBinaryVibrationME {
javaObject := new(AllBinaryVibrationME)
 return JavaInit_NewAllBinaryVibrationME(javaObject, javaObject) }
func JavaInit_NewAllBinaryVibrationME(this *AllBinaryVibrationME, javaSelf any) *AllBinaryVibrationME {
this.javaDesktopSelf = javaSelf

    
    return this
}


func (this *AllBinaryVibrationME) Vibrate(duration int, type_ int, volume int) {
}

func (this *AllBinaryVibrationME) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinaryVibrationME) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
