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

package ag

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
    . "org/allbinary"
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
var _ = Java_Equals

type TerrainPatrolAIFactory struct {
}

// Implements ArtificialIntelligenceInterfaceFactoryInterface


func NewTerrainPatrolAIFactory() *TerrainPatrolAIFactory {
javaObject := new(TerrainPatrolAIFactory)
 return JavaInit_NewTerrainPatrolAIFactory(javaObject, javaObject) }
func JavaInit_NewTerrainPatrolAIFactory(this *TerrainPatrolAIFactory, javaSelf any) *TerrainPatrolAIFactory {
    
    return this
}


// throws Exception
func (this *TerrainPatrolAIFactory) GetInstance(hashtable *ABHashtable[any, any], ownerLayerInterface IAllBinaryLayer, gameInput IGameInput) ArtificialIntelligenceInterface {
ownerLayerInterface = JavaDesktopDynamic(ownerLayerInterface)

gameInput = JavaDesktopDynamic(gameInput)

        hashtable.Put((*BasePatrolAI_MAX_DISTANCE_Access()), SmallIntegerSingletonFactory_GetInstance().GetAt(220))
        return NewTerrainPatrolAI(hashtable, ownerLayerInterface, gameInput)
}
