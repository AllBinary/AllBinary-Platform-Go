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

type InGameFeatureChoiceGroups struct {
    Hashtable *ABHashtable[any, any]
}

var InGameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive *InGameFeatureChoiceGroups 
var InGameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple *InGameFeatureChoiceGroups 

func (this *InGameFeatureChoiceGroups) initFields() {
    this.Hashtable = StdUtil_GetInstance().CreateHashtable()
}


func NewInGameFeatureChoiceGroups() *InGameFeatureChoiceGroups {
javaObject := new(InGameFeatureChoiceGroups)
 return JavaInit_NewInGameFeatureChoiceGroups(javaObject, javaObject) }
func JavaInit_NewInGameFeatureChoiceGroups(this *InGameFeatureChoiceGroups, javaSelf any) *InGameFeatureChoiceGroups {
InGameFeatureChoiceGroups_EnsureInitialized()

    
    this.initFields()
    return this
}


func InGameFeatureChoiceGroups_GetExclusiveInstance() *InGameFeatureChoiceGroups {
InGameFeatureChoiceGroups_EnsureInitialized()

        return (*InGameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive_Access())
}


func InGameFeatureChoiceGroups_GetMultipleInstance() *InGameFeatureChoiceGroups {
InGameFeatureChoiceGroups_EnsureInitialized()

        return (*InGameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple_Access())
}


func (this *InGameFeatureChoiceGroups) Get() *ABHashtable[any, any] {
        return this.Hashtable
}


func (this *InGameFeatureChoiceGroups) Add(name string, list IBasicArrayList) {
list = JavaDesktopDynamic(list)

        this.Hashtable.Put(name, list)
}


var InGameFeatureChoiceGroups_classInit JavaClassInit
func InGameFeatureChoiceGroups_EnsureInitialized() {
InGameFeatureChoiceGroups_classInit.Ensure(func() {
InGameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive = NewInGameFeatureChoiceGroups()
InGameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple = NewInGameFeatureChoiceGroups()
})
}
func InGameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive_Access() **InGameFeatureChoiceGroups { InGameFeatureChoiceGroups_EnsureInitialized(); return &InGameFeatureChoiceGroups_GameFeatureChoiceGroupsExclusive }
func InGameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple_Access() **InGameFeatureChoiceGroups { InGameFeatureChoiceGroups_EnsureInitialized(); return &InGameFeatureChoiceGroups_GameFeatureChoiceGroupsMultiple }
