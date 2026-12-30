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

type LevelLayersFinder struct {
    EnumerationUtil *EnumerationUtil
}

var LevelLayersFinder_Instance *LevelLayersFinder 

func (this *LevelLayersFinder) initFields() {
    this.EnumerationUtil = EnumerationUtil_GetInstance()
}

func NewLevelLayersFinder() *LevelLayersFinder {
javaObject := new(LevelLayersFinder)
 return JavaInit_NewLevelLayersFinder(javaObject, javaObject) }
func JavaInit_NewLevelLayersFinder(this *LevelLayersFinder, javaSelf any) *LevelLayersFinder {
LevelLayersFinder_EnsureInitialized()

    
    this.initFields()
    return this
}


func LevelLayersFinder_GetInstance() *LevelLayersFinder {
LevelLayersFinder_EnsureInitialized()

        return (*LevelLayersFinder_Instance_Access())
}


func (this *LevelLayersFinder) Get(hashtable *ABHashtable[any, any]) IBasicArrayList {
        var smallIntegerSingletonFactory *SmallIntegerSingletonFactory = SmallIntegerSingletonFactory_GetInstance(); _ = smallIntegerSingletonFactory
        var list IBasicArrayList = NewBasicArrayListD(); _ = list
        var enumeration Enumeration = hashtable.Keys(); _ = enumeration
        var layerHashtableCanBeNull *ABHashtable[any, any]; _ = layerHashtableCanBeNull
        var integerCanBeNull int; _ = integerCanBeNull
        var cachedIntegerCanBeNull int; _ = cachedIntegerCanBeNull
        for this.EnumerationUtil.HasMoreElements(enumeration) {
            layerHashtableCanBeNull = func() *ABHashtable[any, any] { value := any(hashtable.Get(func() any { value := any(this.EnumerationUtil.NextElement(enumeration)); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero *ABHashtable[any, any]; return zero }; return value.(*ABHashtable[any, any]) }()
            integerCanBeNull = func() int { value := any(layerHashtableCanBeNull.Get(func() any { value := any((*Layer_ID_Access())); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero int; return zero }; return value.(int) }()
            cachedIntegerCanBeNull = smallIntegerSingletonFactory.GetAt(int(integerCanBeNull))
            if !list.Contains(cachedIntegerCanBeNull) {
                list.Add(cachedIntegerCanBeNull)
            }
        }
        return list
}


var LevelLayersFinder_classInit JavaClassInit
func LevelLayersFinder_EnsureInitialized() {
LevelLayersFinder_classInit.Ensure(func() {
LevelLayersFinder_Instance = NewLevelLayersFinder()
})
}
func LevelLayersFinder_Instance_Access() **LevelLayersFinder { LevelLayersFinder_EnsureInitialized(); return &LevelLayersFinder_Instance }
