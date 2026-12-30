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

type CollisionTypeFactory struct {
    NONE *CollisionType
    DAMAGE *CollisionType
    PICKUP *CollisionType
    COLLISION *CollisionType
}

var CollisionTypeFactory_SINGLETON *CollisionTypeFactory 

func (this *CollisionTypeFactory) initFields() {
    this.NONE = NewCollisionType("None")
    this.DAMAGE = NewCollisionType("Damage")
    this.PICKUP = NewCollisionType("Pickup")
    this.COLLISION = NewCollisionType("Collision")
}

func NewCollisionTypeFactory() *CollisionTypeFactory {
javaObject := new(CollisionTypeFactory)
 return JavaInit_NewCollisionTypeFactory(javaObject, javaObject) }
func JavaInit_NewCollisionTypeFactory(this *CollisionTypeFactory, javaSelf any) *CollisionTypeFactory {
CollisionTypeFactory_EnsureInitialized()

    
    this.initFields()
    return this
}


func CollisionTypeFactory_GetInstance() *CollisionTypeFactory {
CollisionTypeFactory_EnsureInitialized()

        return (*CollisionTypeFactory_SINGLETON_Access())
}

var CollisionTypeFactory_classInit JavaClassInit
func CollisionTypeFactory_EnsureInitialized() {
CollisionTypeFactory_classInit.Ensure(func() {
CollisionTypeFactory_SINGLETON = NewCollisionTypeFactory()
})
}
func CollisionTypeFactory_SINGLETON_Access() **CollisionTypeFactory { CollisionTypeFactory_EnsureInitialized(); return &CollisionTypeFactory_SINGLETON }
