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

type GameTypeFactory struct {
    NULL_GAME_TYPE_ARRAY []*GameType
    NONE *GameType
    SINGLE_PLAYER *GameType
    MULTI_PLAYER *GameType
    BOT *GameType
}

var GameTypeFactory_Instance *GameTypeFactory 

func (this *GameTypeFactory) initFields() {
    this.NULL_GAME_TYPE_ARRAY = make([]*GameType, 0)
    this.NONE = NewGameType(StringUtil_GetInstance().NULL_STRING)
    this.SINGLE_PLAYER = NewGameType("Single Player")
    this.MULTI_PLAYER = NewGameType("Multi Player")
    this.BOT = NewGameType("Artificial Player")
}

func NewGameTypeFactory() *GameTypeFactory {
javaObject := new(GameTypeFactory)
 return JavaInit_NewGameTypeFactory(javaObject, javaObject) }
func JavaInit_NewGameTypeFactory(this *GameTypeFactory, javaSelf any) *GameTypeFactory {
GameTypeFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func GameTypeFactory_GetInstance() *GameTypeFactory {
GameTypeFactory_EnsureInitialized()

        return (*GameTypeFactory_Instance_Access())
}


var GameTypeFactory_classInit JavaClassInit
func GameTypeFactory_EnsureInitialized() {
GameTypeFactory_classInit.Ensure(func() {
GameTypeFactory_Instance = NewGameTypeFactory()
})
}
func GameTypeFactory_Instance_Access() **GameTypeFactory { GameTypeFactory_EnsureInitialized(); return &GameTypeFactory_Instance }
