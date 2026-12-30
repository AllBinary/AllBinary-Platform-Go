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

type PathCacheFactory struct {
    BasicArrayListUtil *BasicArrayListUtil
    Hashtable *ABHashtable[any, any]
}

var PathCacheFactory_PathFactory *PathCacheFactory 

func (this *PathCacheFactory) initFields() {
    this.BasicArrayListUtil = BasicArrayListUtil_GetInstance()
    this.Hashtable = StdUtil_GetInstance().CreateHashtable()
}


func NewPathCacheFactory() *PathCacheFactory {
javaObject := new(PathCacheFactory)
 return JavaInit_NewPathCacheFactory(javaObject, javaObject) }
func JavaInit_NewPathCacheFactory(this *PathCacheFactory, javaSelf any) *PathCacheFactory {
PathCacheFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func PathCacheFactory_GetInstance() *PathCacheFactory {
PathCacheFactory_EnsureInitialized()

        return (*PathCacheFactory_PathFactory_Access())
}


func (this *PathCacheFactory) GetSize() int {
        return this.Hashtable.Size()
}


func (this *PathCacheFactory) Add(pathId int, list IBasicArrayList) {
list = JavaDesktopDynamic(list)

        this.Hashtable.Put(pathId, list)
}


func (this *PathCacheFactory) Remove(pathId int) {
        this.Hashtable.Remove(pathId)
}


// throws Exception
func (this *PathCacheFactory) RemoveAll() {
        this.Hashtable.Clear()
        if this.Hashtable.Size() > 0 {
            panic(errors.New(JavaDesktopString("Did not clear")))
        }
}


// throws Exception
func (this *PathCacheFactory) GetOrCreate(pathIdInteger int) IBasicArrayList {
        var listCanBeNull any = this.Hashtable.Get(pathIdInteger); _ = listCanBeNull
        if listCanBeNull == nil {
            listCanBeNull = this.BasicArrayListUtil.GetImmutableInstance()
        }
        return func() IBasicArrayList { value := any(listCanBeNull); if value == nil { var zero IBasicArrayList; return zero }; return value.(IBasicArrayList) }()
}

var PathCacheFactory_classInit JavaClassInit
func PathCacheFactory_EnsureInitialized() {
PathCacheFactory_classInit.Ensure(func() {
PathCacheFactory_PathFactory = NewPathCacheFactory()
})
}
func PathCacheFactory_PathFactory_Access() **PathCacheFactory { PathCacheFactory_EnsureInitialized(); return &PathCacheFactory_PathFactory }
