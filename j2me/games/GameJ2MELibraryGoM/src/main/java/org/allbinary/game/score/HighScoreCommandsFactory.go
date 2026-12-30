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

type HighScoreCommandsFactory struct {
    HighScoreCommandsBaseFactory
}

var HighScoreCommandsFactory_Instance *HighScoreCommandsFactory 


func HighScoreCommandsFactory_GetInstance() *HighScoreCommandsFactory {
HighScoreCommandsFactory_EnsureInitialized()

        return (*HighScoreCommandsFactory_Instance_Access())
}


func NewHighScoreCommandsFactory() *HighScoreCommandsFactory {
javaObject := new(HighScoreCommandsFactory)
 return JavaInit_NewHighScoreCommandsFactory(javaObject, javaObject) }
func JavaInit_NewHighScoreCommandsFactory(this *HighScoreCommandsFactory, javaSelf any) *HighScoreCommandsFactory {
HighScoreCommandsFactory_EnsureInitialized()

    
        JavaInit_NewHighScoreCommandsBaseFactory(&this.HighScoreCommandsBaseFactory, javaSelf, []ICommand{HighScoreCommands_GetInstance().PERSONAL, HighScoreCommands_GetInstance().WORLD})
    return this
}

var HighScoreCommandsFactory_classInit JavaClassInit
func HighScoreCommandsFactory_EnsureInitialized() {
HighScoreCommandsFactory_classInit.Ensure(func() {
HighScoreCommandsFactory_Instance = NewHighScoreCommandsFactory()
})
}
func HighScoreCommandsFactory_Instance_Access() **HighScoreCommandsFactory { HighScoreCommandsFactory_EnsureInitialized(); return &HighScoreCommandsFactory_Instance }
