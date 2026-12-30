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

type GameFeatureChoiceGroups struct {
    Hashtable *ABHashtable[any, any]
}

var GameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive *GameFeatureChoiceGroups 
var GameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple *GameFeatureChoiceGroups 

func (this *GameFeatureChoiceGroups) initFields() {
    this.Hashtable = StdUtil_GetInstance().CreateHashtable()
}


func NewGameFeatureChoiceGroups() *GameFeatureChoiceGroups {
javaObject := new(GameFeatureChoiceGroups)
 return JavaInit_NewGameFeatureChoiceGroups(javaObject, javaObject) }
func JavaInit_NewGameFeatureChoiceGroups(this *GameFeatureChoiceGroups, javaSelf any) *GameFeatureChoiceGroups {
GameFeatureChoiceGroups_EnsureInitialized()

    
    this.initFields()
    return this
}


func GameFeatureChoiceGroups_GetExclusiveInstance() *GameFeatureChoiceGroups {
GameFeatureChoiceGroups_EnsureInitialized()

        return (*GameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive_Access())
}


func GameFeatureChoiceGroups_GetMultipleInstance() *GameFeatureChoiceGroups {
GameFeatureChoiceGroups_EnsureInitialized()

        return (*GameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple_Access())
}


func (this *GameFeatureChoiceGroups) Get() *ABHashtable[any, any] {
        return this.Hashtable
}


func (this *GameFeatureChoiceGroups) Add(name string, list IBasicArrayList) {
list = JavaDesktopDynamic(list)

        this.Hashtable.Put(name, list)
}


var GameFeatureChoiceGroups_classInit JavaClassInit
func GameFeatureChoiceGroups_EnsureInitialized() {
GameFeatureChoiceGroups_classInit.Ensure(func() {
GameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive = NewGameFeatureChoiceGroups()
GameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple = NewGameFeatureChoiceGroups()
})
}
func GameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive_Access() **GameFeatureChoiceGroups { GameFeatureChoiceGroups_EnsureInitialized(); return &GameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive }
func GameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple_Access() **GameFeatureChoiceGroups { GameFeatureChoiceGroups_EnsureInitialized(); return &GameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple }
