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

type DamageableBaseBehavior struct {
}

// Implements DamageableInterface

var DamageableBaseBehavior_Instance *DamageableBaseBehavior = NewDamageableBaseBehavior()

func NewDamageableBaseBehavior() *DamageableBaseBehavior {
    this := &DamageableBaseBehavior{}
    return this
}


func DamageableBaseBehavior_GetInstance() *DamageableBaseBehavior {
        return DamageableBaseBehavior_Instance
}


func (this *DamageableBaseBehavior) GetName() string {
        return Java_ClassName(reflect.TypeOf(this))
}


// throws Exception
func (this *DamageableBaseBehavior) Damage(damage int, damageType int) {
}


// throws Exception
func (this *DamageableBaseBehavior) GetDamage(damageType int) int {
        return 6000
}

