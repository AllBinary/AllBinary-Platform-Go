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

type GameKeyEventUtil struct {
}



func NewGameKeyEventUtil() *GameKeyEventUtil {
javaObject := new(GameKeyEventUtil)
 return JavaInit_NewGameKeyEventUtil(javaObject, javaObject) }
func JavaInit_NewGameKeyEventUtil(this *GameKeyEventUtil, javaSelf any) *GameKeyEventUtil {
    
    return this
}


func GameKeyEventUtil_GetKey(anyType any) int {
        var gameKeyEvent *GameKeyEvent = func() *GameKeyEvent { value := any(anyType); if value == nil { var zero *GameKeyEvent; return zero }; return value.(*GameKeyEvent) }(); _ = gameKeyEvent
        return gameKeyEvent.GetKey()
}

