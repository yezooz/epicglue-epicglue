// +build integration

package item_store_postgres_test

import (
	"testing"
)

const (
	USER_ID = 3
)

//func TestGlue(t *testing.T) {
//	tempItem := test_helper.TestItem()
//	_ = test_helper.TestUserItem(model.LoadUser(USER_ID), tempItem)
//
//	fmt.Printf("Stored %s\n", tempItem.Hash)
//
//	tempItems := &model.Items{}
//	tempItems.AddItem(tempItem)
//
//	// TODO: check if item is not glued in DB
//
//	//	manager := item_manager.NewDefaultItemManager(1)
//	//	manager.Glue(tempItems)
//
//	// TODO: check if item is glued in DB
//}

func TestUnglue(t *testing.T) {

}
