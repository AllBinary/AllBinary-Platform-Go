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

type ArtificialIntelligenceInterfaceFactoryInterfaceFactory struct {
    List IBasicArrayList
}

var ArtificialIntelligenceInterfaceFactoryInterfaceFactory_SINGLETON *ArtificialIntelligenceInterfaceFactoryInterfaceFactory 

func (this *ArtificialIntelligenceInterfaceFactoryInterfaceFactory) initFields() {
    this.List = BasicArrayListUtil_GetInstance().GetImmutableInstance()
}

func NewArtificialIntelligenceInterfaceFactoryInterfaceFactory() *ArtificialIntelligenceInterfaceFactoryInterfaceFactory {
javaObject := new(ArtificialIntelligenceInterfaceFactoryInterfaceFactory)
 return JavaInit_NewArtificialIntelligenceInterfaceFactoryInterfaceFactory(javaObject, javaObject) }
func JavaInit_NewArtificialIntelligenceInterfaceFactoryInterfaceFactory(this *ArtificialIntelligenceInterfaceFactoryInterfaceFactory, javaSelf any) *ArtificialIntelligenceInterfaceFactoryInterfaceFactory {
ArtificialIntelligenceInterfaceFactoryInterfaceFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func (this *ArtificialIntelligenceInterfaceFactoryInterfaceFactory) Clear() {
        this.List = NewBasicArrayListD()
}


func ArtificialIntelligenceInterfaceFactoryInterfaceFactory_GetInstance() *ArtificialIntelligenceInterfaceFactoryInterfaceFactory {
ArtificialIntelligenceInterfaceFactoryInterfaceFactory_EnsureInitialized()

        return (*ArtificialIntelligenceInterfaceFactoryInterfaceFactory_SINGLETON_Access())
}


func (this *ArtificialIntelligenceInterfaceFactoryInterfaceFactory) GetInstanceFromCollection(hashtable *ABHashtable[any, any]) ArtificialIntelligenceInterfaceFactoryInterface {
        var typeInteger int = func() int { value := any(hashtable.Get(func() any { value := any((*BasicAI_ID_Access())); if value == nil { var zero any; return zero }; return value.(any) }())); if value == nil { var zero int; return zero }; return value.(int) }(); _ = typeInteger
        var type_ int = int(typeInteger); _ = type_
        var artificialIntelligenceInterfaceFactoryInterface ArtificialIntelligenceInterfaceFactoryInterface = func() ArtificialIntelligenceInterfaceFactoryInterface { value := any(this.List.BasicArrayList_().ObjectArray[type_ - 1]); if value == nil { var zero ArtificialIntelligenceInterfaceFactoryInterface; return zero }; return value.(ArtificialIntelligenceInterfaceFactoryInterface) }(); _ = artificialIntelligenceInterfaceFactoryInterface
        return artificialIntelligenceInterfaceFactoryInterface
}


func (this *ArtificialIntelligenceInterfaceFactoryInterfaceFactory) Add(artificialIntelligenceInterfaceFactoryInterface ArtificialIntelligenceInterfaceFactoryInterface) {
artificialIntelligenceInterfaceFactoryInterface = JavaDesktopDynamic(artificialIntelligenceInterfaceFactoryInterface)

        this.List.Add(artificialIntelligenceInterfaceFactoryInterface)
}

var ArtificialIntelligenceInterfaceFactoryInterfaceFactory_classInit JavaClassInit
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory_EnsureInitialized() {
ArtificialIntelligenceInterfaceFactoryInterfaceFactory_classInit.Ensure(func() {
ArtificialIntelligenceInterfaceFactoryInterfaceFactory_SINGLETON = NewArtificialIntelligenceInterfaceFactoryInterfaceFactory()
})
}
func ArtificialIntelligenceInterfaceFactoryInterfaceFactory_SINGLETON_Access() **ArtificialIntelligenceInterfaceFactoryInterfaceFactory { ArtificialIntelligenceInterfaceFactoryInterfaceFactory_EnsureInitialized(); return &ArtificialIntelligenceInterfaceFactoryInterfaceFactory_SINGLETON }
