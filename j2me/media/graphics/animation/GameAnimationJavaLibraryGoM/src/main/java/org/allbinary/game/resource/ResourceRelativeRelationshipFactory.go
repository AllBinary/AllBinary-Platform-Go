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

type ResourceRelativeRelationshipFactory struct {
javaDesktopSelf any

    BasicArrayListUtil *BasicArrayListUtil
    Hashtable *ABHashtable[any, any]
    Initialized bool
}

// Implements ResourceRelativeRelationshipFactoryInterface

// The Java class ResourceRelativeRelationshipFactory has subclasses so its variables are this interface
type IResourceRelativeRelationshipFactory interface {
    ResourceRelativeRelationshipFactory_() *ResourceRelativeRelationshipFactory
    Init(level int)
    GetResourceRelativeRelationshipList(resource string) IBasicArrayList
    AddResourceRelativeRelationship(resource string, hardPoint IRelativeRelationship)
    IsLoadingLevel(level int) bool
    IsFeature() bool
    SetInitialized(initialized bool)
    IsInitialized() bool
}

func (this *ResourceRelativeRelationshipFactory) ResourceRelativeRelationshipFactory_() *ResourceRelativeRelationshipFactory {
    return this
}


func (this *ResourceRelativeRelationshipFactory) initFields() {
    this.BasicArrayListUtil = BasicArrayListUtil_GetInstance()
    this.Hashtable = StdUtil_GetInstance().CreateHashtable()
    
}

func NewResourceRelativeRelationshipFactory() *ResourceRelativeRelationshipFactory {
javaObject := new(ResourceRelativeRelationshipFactory)
 return JavaInit_NewResourceRelativeRelationshipFactory(javaObject, javaObject) }
func JavaInit_NewResourceRelativeRelationshipFactory(this *ResourceRelativeRelationshipFactory, javaSelf any) *ResourceRelativeRelationshipFactory {
this.javaDesktopSelf = javaSelf

    
    this.initFields()
    return this
}


// throws Exception
func (this *ResourceRelativeRelationshipFactory) Init(level int) {
        this.SetInitialized(true)
}


// throws Exception
func (this *ResourceRelativeRelationshipFactory) GetResourceRelativeRelationshipList(resource string) IBasicArrayList {
        var listCanBeNull any = this.Hashtable.Get(resource); _ = listCanBeNull
        if listCanBeNull == nil {
            return this.BasicArrayListUtil.GetImmutableInstance()
        }
        return func() IBasicArrayList { value := any(listCanBeNull); if value == nil { var zero IBasicArrayList; return zero }; return value.(IBasicArrayList) }()
}


// throws Exception
func (this *ResourceRelativeRelationshipFactory) AddResourceRelativeRelationship(resource string, hardPoint IRelativeRelationship) {
hardPoint = JavaDesktopDynamic(hardPoint)

        var list IBasicArrayList = this.GetResourceRelativeRelationshipList(resource); _ = list
        if list == this.BasicArrayListUtil.GetImmutableInstance() {
            list = NewBasicArrayListD()
        }
        list.Add(hardPoint)
        this.Hashtable.Put(resource, list)
}


func (this *ResourceRelativeRelationshipFactory) IsLoadingLevel(level int) bool {
        return false
}


func (this *ResourceRelativeRelationshipFactory) IsFeature() bool {
        return false
}


func (this *ResourceRelativeRelationshipFactory) SetInitialized(initialized bool) {
        this.Initialized = initialized
}


func (this *ResourceRelativeRelationshipFactory) IsInitialized() bool {
        return this.Initialized
}

func (this *ResourceRelativeRelationshipFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ResourceRelativeRelationshipFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
