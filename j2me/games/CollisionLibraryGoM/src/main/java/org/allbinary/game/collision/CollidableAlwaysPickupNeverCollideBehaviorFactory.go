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

type CollidableAlwaysPickupNeverCollideBehaviorFactory struct {
    CollidableBaseBehaviorFactory
    Instance *CollidableAlwaysPickupNeverCollideBehavior
}

var CollidableAlwaysPickupNeverCollideBehaviorFactory_InstanceC *CollidableAlwaysPickupNeverCollideBehaviorFactory 

func (this *CollidableAlwaysPickupNeverCollideBehaviorFactory) initFields() {
    this.Instance = NewCollidableAlwaysPickupNeverCollideBehavior()
}

func NewCollidableAlwaysPickupNeverCollideBehaviorFactory() *CollidableAlwaysPickupNeverCollideBehaviorFactory {
javaObject := new(CollidableAlwaysPickupNeverCollideBehaviorFactory)
 return JavaInit_NewCollidableAlwaysPickupNeverCollideBehaviorFactory(javaObject, javaObject) }
func JavaInit_NewCollidableAlwaysPickupNeverCollideBehaviorFactory(this *CollidableAlwaysPickupNeverCollideBehaviorFactory, javaSelf any) *CollidableAlwaysPickupNeverCollideBehaviorFactory {
CollidableAlwaysPickupNeverCollideBehaviorFactory_EnsureInitialized()

    
    JavaInit_NewCollidableBaseBehaviorFactory(&this.CollidableBaseBehaviorFactory, javaSelf)
    this.initFields()
    return this
}


func CollidableAlwaysPickupNeverCollideBehaviorFactory_GetInstance() *CollidableAlwaysPickupNeverCollideBehaviorFactory {
CollidableAlwaysPickupNeverCollideBehaviorFactory_EnsureInitialized()

        return (*CollidableAlwaysPickupNeverCollideBehaviorFactory_InstanceC_Access())
}


func (this *CollidableAlwaysPickupNeverCollideBehaviorFactory) CreateBehavior() ICollidableBaseBehavior {
        return this.Instance
}

var CollidableAlwaysPickupNeverCollideBehaviorFactory_classInit JavaClassInit
func CollidableAlwaysPickupNeverCollideBehaviorFactory_EnsureInitialized() {
CollidableAlwaysPickupNeverCollideBehaviorFactory_classInit.Ensure(func() {
CollidableAlwaysPickupNeverCollideBehaviorFactory_InstanceC = NewCollidableAlwaysPickupNeverCollideBehaviorFactory()
})
}
func CollidableAlwaysPickupNeverCollideBehaviorFactory_InstanceC_Access() **CollidableAlwaysPickupNeverCollideBehaviorFactory { CollidableAlwaysPickupNeverCollideBehaviorFactory_EnsureInitialized(); return &CollidableAlwaysPickupNeverCollideBehaviorFactory_InstanceC }
