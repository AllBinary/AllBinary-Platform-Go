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

type GameKeyUtil struct {
}

var GameKeyUtil_Instance *GameKeyUtil 

func NewGameKeyUtil() *GameKeyUtil {
javaObject := new(GameKeyUtil)
 return JavaInit_NewGameKeyUtil(javaObject, javaObject) }
func JavaInit_NewGameKeyUtil(this *GameKeyUtil, javaSelf any) *GameKeyUtil {
GameKeyUtil_EnsureInitialized()

    
    return this
}


func (this *GameKeyUtil) IsDirectionKey(key int) bool {
        if key == Canvas_UP || key == Canvas_DOWN || key == Canvas_LEFT || key == Canvas_RIGHT {
            return true
        } else {
            return false
        }
    panic("unreachable")
}


func GameKeyUtil_GetInstance() *GameKeyUtil {
GameKeyUtil_EnsureInitialized()

        return (*GameKeyUtil_Instance_Access())
}


var GameKeyUtil_classInit JavaClassInit
func GameKeyUtil_EnsureInitialized() {
GameKeyUtil_classInit.Ensure(func() {
GameKeyUtil_Instance = NewGameKeyUtil()
})
}
func GameKeyUtil_Instance_Access() **GameKeyUtil { GameKeyUtil_EnsureInitialized(); return &GameKeyUtil_Instance }
