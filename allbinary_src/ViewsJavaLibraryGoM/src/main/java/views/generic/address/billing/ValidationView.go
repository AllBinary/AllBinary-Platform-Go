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

type ValidationView struct {
    BillingAddressesView
}

// Implements ValidationComponentInterface



func NewValidationView(transformInfoInterface TransformInfoInterface) *ValidationView {
    this := &ValidationView{}
        this.BillingAddressesView = *NewBillingAddressesView(transformInfoInterface)
    return this
}


func (this *ValidationView) IsValid() bool {
        var billingAddressesEntity *BillingAddressesEntity = NewBillingAddressesEntity(this.GetWeblisketSession().GetUserName()); _ = billingAddressesEntity
        this.StreetAddresses = billingAddressesEntity.Get().(IBasicArrayList)
        if this.StreetAddresses == nil {
            return false
        }
        if this.StreetAddresses.Size() < 1 {
            return false
        }
        return true
}


func (this *ValidationView) ValidationInfo() string {
        return "No Billing Addresses to display.<br />"
}


func (this *ValidationView) ToValidationInfoDoc() *Document {
        return nil
}


func (this *ValidationView) ToValidationInfoNode(document *Document) *Node {
        return nil
}


// throws Exception
func (this *ValidationView) GetTransformInfoInterface() TransformInfoInterface {
        return this.BillingAddressesView.GetTransformInfoInterface()
}

