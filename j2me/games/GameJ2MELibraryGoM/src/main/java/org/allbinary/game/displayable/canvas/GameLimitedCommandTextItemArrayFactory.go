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

type GameLimitedCommandTextItemArrayFactory struct {
    CommandTextItemArrayFactory *CommandTextItemArrayFactory
}

var GameLimitedCommandTextItemArrayFactory_Instance *GameLimitedCommandTextItemArrayFactory 

func (this *GameLimitedCommandTextItemArrayFactory) initFields() {
    this.CommandTextItemArrayFactory = NewCommandTextItemArrayFactory(NewLimitCommandsVisitor())
}

func NewGameLimitedCommandTextItemArrayFactory() *GameLimitedCommandTextItemArrayFactory {
javaObject := new(GameLimitedCommandTextItemArrayFactory)
 return JavaInit_NewGameLimitedCommandTextItemArrayFactory(javaObject, javaObject) }
func JavaInit_NewGameLimitedCommandTextItemArrayFactory(this *GameLimitedCommandTextItemArrayFactory, javaSelf any) *GameLimitedCommandTextItemArrayFactory {
GameLimitedCommandTextItemArrayFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func GameLimitedCommandTextItemArrayFactory_GetInstance() *GameLimitedCommandTextItemArrayFactory {
GameLimitedCommandTextItemArrayFactory_EnsureInitialized()

        return (*GameLimitedCommandTextItemArrayFactory_Instance_Access())
}


func (this *GameLimitedCommandTextItemArrayFactory) GetCommandTextItemArrayFactory() *CommandTextItemArrayFactory {
        return this.CommandTextItemArrayFactory
}

var GameLimitedCommandTextItemArrayFactory_classInit JavaClassInit
func GameLimitedCommandTextItemArrayFactory_EnsureInitialized() {
GameLimitedCommandTextItemArrayFactory_classInit.Ensure(func() {
GameLimitedCommandTextItemArrayFactory_Instance = NewGameLimitedCommandTextItemArrayFactory()
})
}
func GameLimitedCommandTextItemArrayFactory_Instance_Access() **GameLimitedCommandTextItemArrayFactory { GameLimitedCommandTextItemArrayFactory_EnsureInitialized(); return &GameLimitedCommandTextItemArrayFactory_Instance }
