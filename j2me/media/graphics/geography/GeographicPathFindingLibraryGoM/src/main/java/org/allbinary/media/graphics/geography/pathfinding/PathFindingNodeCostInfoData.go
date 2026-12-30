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

type PathFindingNodeCostInfoData struct {
    MAX_TOTAL_COST int
    MAX_NODE_COST int
}

var PathFindingNodeCostInfoData_Instance *PathFindingNodeCostInfoData 

func (this *PathFindingNodeCostInfoData) initFields() {
    this.MAX_TOTAL_COST = Integer_MAX_VALUE
    this.MAX_NODE_COST = Integer_MAX_VALUE / 10000
}


func PathFindingNodeCostInfoData_GetInstance() *PathFindingNodeCostInfoData {
PathFindingNodeCostInfoData_EnsureInitialized()

        return (*PathFindingNodeCostInfoData_Instance_Access())
}


func NewPathFindingNodeCostInfoData() *PathFindingNodeCostInfoData {
javaObject := new(PathFindingNodeCostInfoData)
 return JavaInit_NewPathFindingNodeCostInfoData(javaObject, javaObject) }
func JavaInit_NewPathFindingNodeCostInfoData(this *PathFindingNodeCostInfoData, javaSelf any) *PathFindingNodeCostInfoData {
PathFindingNodeCostInfoData_EnsureInitialized()

    
    this.initFields()
    return this
}

var PathFindingNodeCostInfoData_classInit JavaClassInit
func PathFindingNodeCostInfoData_EnsureInitialized() {
PathFindingNodeCostInfoData_classInit.Ensure(func() {
PathFindingNodeCostInfoData_Instance = NewPathFindingNodeCostInfoData()
})
}
func PathFindingNodeCostInfoData_Instance_Access() **PathFindingNodeCostInfoData { PathFindingNodeCostInfoData_EnsureInitialized(); return &PathFindingNodeCostInfoData_Instance }
