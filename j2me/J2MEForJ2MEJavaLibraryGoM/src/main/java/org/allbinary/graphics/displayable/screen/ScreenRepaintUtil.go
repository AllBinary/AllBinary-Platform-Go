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

type ScreenRepaintUtil struct {
}


func NewScreenRepaintUtil() *ScreenRepaintUtil {
javaObject := new(ScreenRepaintUtil)
 return JavaInit_NewScreenRepaintUtil(javaObject, javaObject) }
func JavaInit_NewScreenRepaintUtil(this *ScreenRepaintUtil, javaSelf any) *ScreenRepaintUtil {
    
    return this
}


func ScreenRepaintUtil_Repaint(displayable IDisplayable) {
displayable = JavaDesktopDynamic(displayable)

}

