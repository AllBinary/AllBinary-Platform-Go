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

type GameTickTimeDelayHelperFactory struct {
}

var GameTickTimeDelayHelperFactory_Instance *GameTickTimeDelayHelper 


func GameTickTimeDelayHelperFactory_GetInstance() *GameTickTimeDelayHelper {
GameTickTimeDelayHelperFactory_EnsureInitialized()

        return (*GameTickTimeDelayHelperFactory_Instance_Access())
}


func NewGameTickTimeDelayHelperFactory() *GameTickTimeDelayHelperFactory {
javaObject := new(GameTickTimeDelayHelperFactory)
 return JavaInit_NewGameTickTimeDelayHelperFactory(javaObject, javaObject) }
func JavaInit_NewGameTickTimeDelayHelperFactory(this *GameTickTimeDelayHelperFactory, javaSelf any) *GameTickTimeDelayHelperFactory {
GameTickTimeDelayHelperFactory_EnsureInitialized()

    
    return this
}


var GameTickTimeDelayHelperFactory_classInit JavaClassInit
func GameTickTimeDelayHelperFactory_EnsureInitialized() {
GameTickTimeDelayHelperFactory_classInit.Ensure(func() {
GameTickTimeDelayHelperFactory_Instance = NewGameTickTimeDelayHelper(-1)
})
}
func GameTickTimeDelayHelperFactory_Instance_Access() **GameTickTimeDelayHelper { GameTickTimeDelayHelperFactory_EnsureInitialized(); return &GameTickTimeDelayHelperFactory_Instance }
