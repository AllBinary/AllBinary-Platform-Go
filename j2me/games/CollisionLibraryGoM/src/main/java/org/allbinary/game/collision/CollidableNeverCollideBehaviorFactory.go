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

type CollidableNeverCollideBehaviorFactory struct {
    CollidableBaseBehaviorFactory
    Instance ICollidableNeverCollideBehavior
}

var CollidableNeverCollideBehaviorFactory_InstanceC *CollidableNeverCollideBehaviorFactory 

func (this *CollidableNeverCollideBehaviorFactory) initFields() {
    this.Instance = NewCollidableNeverCollideBehavior(false)
}

func NewCollidableNeverCollideBehaviorFactory() *CollidableNeverCollideBehaviorFactory {
javaObject := new(CollidableNeverCollideBehaviorFactory)
 return JavaInit_NewCollidableNeverCollideBehaviorFactory(javaObject, javaObject) }
func JavaInit_NewCollidableNeverCollideBehaviorFactory(this *CollidableNeverCollideBehaviorFactory, javaSelf any) *CollidableNeverCollideBehaviorFactory {
CollidableNeverCollideBehaviorFactory_EnsureInitialized()

    
    JavaInit_NewCollidableBaseBehaviorFactory(&this.CollidableBaseBehaviorFactory, javaSelf)
    this.initFields()
    return this
}


func CollidableNeverCollideBehaviorFactory_GetInstance() *CollidableNeverCollideBehaviorFactory {
CollidableNeverCollideBehaviorFactory_EnsureInitialized()

        return (*CollidableNeverCollideBehaviorFactory_InstanceC_Access())
}


func (this *CollidableNeverCollideBehaviorFactory) CreateBehavior() ICollidableBaseBehavior {
        return this.Instance
}

var CollidableNeverCollideBehaviorFactory_classInit JavaClassInit
func CollidableNeverCollideBehaviorFactory_EnsureInitialized() {
CollidableNeverCollideBehaviorFactory_classInit.Ensure(func() {
CollidableNeverCollideBehaviorFactory_InstanceC = NewCollidableNeverCollideBehaviorFactory()
})
}
func CollidableNeverCollideBehaviorFactory_InstanceC_Access() **CollidableNeverCollideBehaviorFactory { CollidableNeverCollideBehaviorFactory_EnsureInitialized(); return &CollidableNeverCollideBehaviorFactory_InstanceC }
