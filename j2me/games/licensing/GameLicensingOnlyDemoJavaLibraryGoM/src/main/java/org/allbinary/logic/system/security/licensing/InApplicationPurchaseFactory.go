/*
 * 
 * To change this license header, choose License Headers in Project Properties. 
 * To change this template file, choose Tools | Templates 
 * and open the template in the editor.  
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

type InApplicationPurchaseFactory struct {
}

var InApplicationPurchaseFactory_Instance *InApplicationPurchaseFactory 


func InApplicationPurchaseFactory_GetInstance() *InApplicationPurchaseFactory {
InApplicationPurchaseFactory_EnsureInitialized()

        return (*InApplicationPurchaseFactory_Instance_Access())
}


func NewInApplicationPurchaseFactory() *InApplicationPurchaseFactory {
javaObject := new(InApplicationPurchaseFactory)
 return JavaInit_NewInApplicationPurchaseFactory(javaObject, javaObject) }
func JavaInit_NewInApplicationPurchaseFactory(this *InApplicationPurchaseFactory, javaSelf any) *InApplicationPurchaseFactory {
InApplicationPurchaseFactory_EnsureInitialized()

    
    return this
}


func (this *InApplicationPurchaseFactory) Init(anyType any, stateObject any) {
}


func (this *InApplicationPurchaseFactory) OnCreate(anyType any, stateObject any) {
}


func (this *InApplicationPurchaseFactory) OnStart() {
}


func (this *InApplicationPurchaseFactory) OnResult(requestCode int, resultCode int, data any) {
}


func (this *InApplicationPurchaseFactory) OnSaveState(anyType any) {
}


func (this *InApplicationPurchaseFactory) OnStop() {
}


func (this *InApplicationPurchaseFactory) OnDestroy() {
}


func (this *InApplicationPurchaseFactory) Purchase(lockableFeature *LockableFeature) {
}


func (this *InApplicationPurchaseFactory) IsPurchased(lockableFeature *LockableFeature) bool {
        return false
}


func (this *InApplicationPurchaseFactory) Add(lockableFeature *LockableFeature) {
}


func (this *InApplicationPurchaseFactory) GetUserName() string {
        return StringUtil_GetInstance().EMPTY_STRING
}


func (this *InApplicationPurchaseFactory) IsEnabled() bool {
        return false
}

var InApplicationPurchaseFactory_classInit JavaClassInit
func InApplicationPurchaseFactory_EnsureInitialized() {
InApplicationPurchaseFactory_classInit.Ensure(func() {
InApplicationPurchaseFactory_Instance = NewInApplicationPurchaseFactory()
})
}
func InApplicationPurchaseFactory_Instance_Access() **InApplicationPurchaseFactory { InApplicationPurchaseFactory_EnsureInitialized(); return &InApplicationPurchaseFactory_Instance }
