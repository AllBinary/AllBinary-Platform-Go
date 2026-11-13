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

type AdvertisementCampaigns struct {
    AdvertisementsVector IBasicArrayList
}

// Implements AdvertisementCampaignsInterface


func (this *AdvertisementCampaigns) initFields() {
    
}


func NewAdvertisementCampaigns(vector IBasicArrayList) *AdvertisementCampaigns {
    this := &AdvertisementCampaigns{}
    this.initFields()
        this.AdvertisementsVector = this.AdvertisementsVector
    return this
}


func (this *AdvertisementCampaigns) Add(advertisementInterface AdvertisementInterface) {
        this.AdvertisementsVector.Add(advertisementInterface)
}


func (this *AdvertisementCampaigns) Get(index int) AdvertisementInterface {
        return func() AdvertisementInterface { value := any(this.AdvertisementsVector.Get(index)); if value == nil { var zero AdvertisementInterface; return zero }; return value.(AdvertisementInterface) }()
}


func (this *AdvertisementCampaigns) Size() int {
        return this.AdvertisementsVector.Size()
}


func (this *AdvertisementCampaigns) IsEnabled() bool {
        return true
}


func (this *AdvertisementCampaigns) Search(advertisementSearchInterface AdvertisementSearchInterface) AdvertisementsInterface {
        return nil
}

