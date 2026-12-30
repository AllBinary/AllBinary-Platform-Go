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

type OnDemandResources struct {
javaDesktopSelf any

    LogUtil *LogUtil
}

// The Java class OnDemandResources has subclasses so its variables are this interface
type IOnDemandResources interface {
    OnDemandResources_() *OnDemandResources
    WaitFor()
    Init()
    InitAt(imageCache IImageCache, resourceAnimationInterfaceFactoryInterfaceFactory IBaseResourceAnimationInterfaceFactoryInterfaceFactory, portion int, loadingString string, index int) int
}

func (this *OnDemandResources) OnDemandResources_() *OnDemandResources {
    return this
}

var OnDemandResources_NULL_ON_DEMAND_RESOURCES IOnDemandResources 

func (this *OnDemandResources) initFields() {
    this.LogUtil = LogUtil_GetInstance()
}


func NewOnDemandResources() *OnDemandResources {
javaObject := new(OnDemandResources)
 return JavaInit_NewOnDemandResources(javaObject, javaObject) }
func JavaInit_NewOnDemandResources(this *OnDemandResources, javaSelf any) *OnDemandResources {
this.javaDesktopSelf = javaSelf

OnDemandResources_EnsureInitialized()

    
    this.initFields()
    return this
}


// throws Exception
func (this *OnDemandResources) WaitFor() {
}


// throws Exception
func (this *OnDemandResources) Init() {
}


// throws Exception
func (this *OnDemandResources) InitAt(imageCache IImageCache, resourceAnimationInterfaceFactoryInterfaceFactory IBaseResourceAnimationInterfaceFactoryInterfaceFactory, portion int, loadingString string, index int) int {
imageCache = JavaDesktopDynamic(imageCache)

resourceAnimationInterfaceFactoryInterfaceFactory = JavaDesktopDynamic(resourceAnimationInterfaceFactoryInterfaceFactory)

        return 0
}

var OnDemandResources_classInit JavaClassInit
func OnDemandResources_EnsureInitialized() {
OnDemandResources_classInit.Ensure(func() {
OnDemandResources_NULL_ON_DEMAND_RESOURCES = NewOnDemandResources()
})
}
func OnDemandResources_NULL_ON_DEMAND_RESOURCES_Access() *IOnDemandResources { OnDemandResources_EnsureInitialized(); return &OnDemandResources_NULL_ON_DEMAND_RESOURCES }

func (this *OnDemandResources) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *OnDemandResources) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
