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
    ShippingAddressesView
}

// Implements ValidationComponentInterface



func NewValidationView(transformInfoInterface TransformInfoInterface) *ValidationView {
    this := &ValidationView{}
        this.ShippingAddressesView = *NewShippingAddressesView(transformInfoInterface)
    return this
}


func (this *ValidationView) IsValid() bool {
        var billingAddressesEntity *ShippingAddressesEntity = NewShippingAddressesEntity(this.GetWeblisketSession().GetUserName()); _ = billingAddressesEntity
        this.StreetAddressList = billingAddressesEntity.Get().(IBasicArrayList)
        if this.StreetAddressList == nil {
            return false
        }
        var size int = this.StreetAddressList.Size(); _ = size
        for index := int(0); index < size; index++ {
            var streetAddress *StreetAddress = func() *StreetAddress { value := any(this.StreetAddressList.Get(index)); if value == nil { var zero *StreetAddress; return zero }; return value.(*StreetAddress) }(); _ = streetAddress
            if streetAddress.IsValid() == false {
                this.StreetAddressList.Remove(streetAddress)
            }
        }
        if this.StreetAddressList.Size() < 1 {
            return false
        }
        return true
}


func (this *ValidationView) ValidationInfo() string {
        return "No Shipping Addresses to display.<br />"
}


func (this *ValidationView) ToValidationInfoDoc() *Document {
        return nil
}


func (this *ValidationView) ToValidationInfoNode(document *Document) *Node {
        return nil
}


// throws Exception
func (this *ValidationView) GetTransformInfoInterface() TransformInfoInterface {
        return this.ShippingAddressesView.GetTransformInfoInterface()
}

