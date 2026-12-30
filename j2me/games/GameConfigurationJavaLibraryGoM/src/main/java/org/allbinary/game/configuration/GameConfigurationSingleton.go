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

type GameConfigurationSingleton struct {
    List IBasicArrayList
    Hashtable *ABHashtable[any, any]
}

var GameConfigurationSingleton_SINGLETON *GameConfigurationSingleton 

func (this *GameConfigurationSingleton) initFields() {
    
    
}


func GameConfigurationSingleton_GetInstance() *GameConfigurationSingleton {
GameConfigurationSingleton_EnsureInitialized()

        return (*GameConfigurationSingleton_SINGLETON_Access())
}


func NewGameConfigurationSingleton() *GameConfigurationSingleton {
javaObject := new(GameConfigurationSingleton)
 return JavaInit_NewGameConfigurationSingleton(javaObject, javaObject) }
func JavaInit_NewGameConfigurationSingleton(this *GameConfigurationSingleton, javaSelf any) *GameConfigurationSingleton {
GameConfigurationSingleton_EnsureInitialized()

    
    this.initFields()
        this.List = NewBasicArrayListD()
        this.Hashtable = StdUtil_GetInstance().CreateHashtable()
    return this
}


func (this *GameConfigurationSingleton) GetInstanceByName(name string) IGameConfiguration {
        return func() IGameConfiguration { value := any(this.Hashtable.Get(name)); if value == nil { var zero IGameConfiguration; return zero }; return value.(IGameConfiguration) }()
}


func (this *GameConfigurationSingleton) GetOptionsBasicArrayList() IBasicArrayList {
        return this.List
}


func (this *GameConfigurationSingleton) Add(gameConfiguration IGameConfiguration) {
gameConfiguration = JavaDesktopDynamic(gameConfiguration)

        this.List.Add(gameConfiguration)
}


func (this *GameConfigurationSingleton) GetHashtable() *ABHashtable[any, any] {
        return this.Hashtable
}


var GameConfigurationSingleton_classInit JavaClassInit
func GameConfigurationSingleton_EnsureInitialized() {
GameConfigurationSingleton_classInit.Ensure(func() {
GameConfigurationSingleton_SINGLETON = NewGameConfigurationSingleton()
})
}
func GameConfigurationSingleton_SINGLETON_Access() **GameConfigurationSingleton { GameConfigurationSingleton_EnsureInitialized(); return &GameConfigurationSingleton_SINGLETON }
