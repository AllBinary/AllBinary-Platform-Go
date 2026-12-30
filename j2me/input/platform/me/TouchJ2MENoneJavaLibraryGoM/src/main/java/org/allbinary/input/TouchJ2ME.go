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

//TouchJ2MENone
type TouchJ2ME struct {
}



func NewTouchJ2ME() *TouchJ2ME {
javaObject := new(TouchJ2ME)
 return JavaInit_NewTouchJ2ME(javaObject, javaObject) }
func JavaInit_NewTouchJ2ME(this *TouchJ2ME, javaSelf any) *TouchJ2ME {
    
    return this
}


func (this *TouchJ2ME) PointerDragged(x int, y int) {
}


func (this *TouchJ2ME) PointerPressed(x int, y int) {
}


func (this *TouchJ2ME) PointerReleased(x int, y int) {
}

