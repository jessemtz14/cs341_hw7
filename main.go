// ------------------------------------------------------------
// CS 341 - Spring 2025
// Homework 07: Password Manager
//
// Author: Jesse Martinez
// UIN: 658653608
//
// Description:
// This program implements a simple password manager in Go
// using a map of slices. Each website (domain) maps to a
// slice of Entry structs containing usernames and passwords.

// readFromFile(filename string) error
// Opens a file and reads website, username, password entries into the map.
// Returns an error if file cannot be opened or read properly.

// listEntries()
// Prints out the current contents of the password map: 
// websites followed by their usernames and passwords.

// addEntry()
// Prompts the user for a new site, username, and password.
// Checks for duplicates and adds the new entry to the map.

// removeEntry()
// Prompts the user for a site and (optionally) a username.
// Removes a single user or an entire site based on input.
// Prints appropriate error messages if input is invalid.

// removeUserFromSite(site string, user string) error
// Helper function that removes a specific user from a specific site.
// If user is not found, returns an error.
// If no users remain at a site, removes the site from the map.

// addEntryToMap(site string, user string, pass string)
// Adds a new Entry struct to the map under the given website.
// Does not check for duplicates — use isDuplicate() first.

// isDuplicate(site string, user string) bool
// Checks if a username already exists under a given website.
// Returns true if duplicate exists, false otherwise.

package main

import (
	"fmt"
	"io"
	"os"
)

// ----------------------------------------------------------------------
//
// Entry struct
// Consists of:
//   - Website
//   - Username
//   - Password
type Entry struct {
	site, user, password string
}

// EntrySlice
// Each website contains a slice of password entries.
// Create a new type to make the code more readable.
type EntrySlice []Entry

// passwordMap
// Package level variable
// Map with
//
//	key: website (type: string)
//	value: slice of password entries (type: EntrySlice)
var passwordMap map[string]EntrySlice

// ----------------------------------------------------------------------
//
// main() function, program starts running here
func main() {
	passwordMap = make(map[string]EntrySlice)

	// Ask user if they want to initialize the map using a file
	fmt.Print("Enter a filename if you would like to initialize the map using a file\n")
	fmt.Print("(or enter N/A if the map should start as empty): ")
	
    var userChoice string // store the users input
	fmt.Scanln(&userChoice) //read the value from the user and store it in userChoice
    fmt.Println()
    if userChoice != "N/A" && userChoice != "n/a"{ // if the users input is not N/A or n/a, then read the file
        // Reading in the file
	    fmt.Println("Initializing map using file...")

        var err error = readFromFile(userChoice)
        if err != nil{ //if an error happens...
	        fmt.Println("**Error opening file. Exiting program...")
            os.Exit(1)// use os.Exit(1) if there is an error
        }
	    fmt.Println("Done reading in file.")
    }
	
	for { //infinite menu loop until the user enters 'X'
        
        // Menu options
        fmt.Println("")
        fmt.Println("Select a menu option: ")
        fmt.Println("	 L to list the contents of the map")
        fmt.Println("	 A to add a new entry to the map")
        fmt.Println("	 R to remove a website and/or user")
        fmt.Println(" or X to exit the program.")
        fmt.Print("Your choice --> ")

        var choice string // variable to store the users input
        fmt.Scanln(&choice) // get the user input

        if choice == "L" || choice == "l"{ // user enters L or l
            listEntries() //call helper function to print the list
        } else if choice == "A" || choice == "a"{ // user enters A or a
            addEntry() // call the helper function to add an entry to the list 
        } else if choice == "R" || choice == "r"{ // user enters R or r
            removeEntry() //call helper function 
        } else if choice == "X" || choice == "x"{
            fmt.Println("Exiting program.")
            return
        } else{ // unknown command 
            fmt.Println("**Error, unknown command. Try again.")
        }
    }
}
// ------------------------------------------------------------------------------------
// readFromFile(filename string) error
// this function reads a file that the user enters. It checks for errors while reading the file and returns them.
// If there are no errors, then it adds all of the entries in the file to the map. Does not return anything, unless it is an error
func readFromFile(filename string) error{
    file, err := os.Open(filename) // os.Open() can be used to open a file for reading
    if err != nil { // If there is an error
        return err // Return the error if you cannot open the file
    }
    defer file.Close() // Wait to close the file until main is done

    for {
        var site, user, pass string
        _, err := fmt.Fscanf(file, "%s %s %s\n", &site, &user, &pass) // read the three strings the user inputs
        if err == io.EOF { // If the error is the end of file, then break out of the loop
            break // Exit loop
        }
        if err != nil { // If the error not nil then return it
            return err // Return the error 
        }

        addEntryToMap(site, user, pass) // Add Entry To Map
    }
    return nil // read successfully
}
// ------------------------------------------------------------------------------------
// addEntryToMap 
// helper function to add entry to map
func addEntryToMap(site, user, pass string){
    passwordMap[site] = append(passwordMap[site], Entry{site, user, pass})
}
// ------------------------------------------------------------------------------------
// listEntries()
// Prints out the contents of the map in the format of:
// fmt.Printf("Website: %s\n", "google.com")
// fmt.Printf("\t %s \t %s\n", "someUserName", "doNotUseThisP@ssw0rd!")
func listEntries(){
    // Listing the contents of the map
    for site, entries := range passwordMap{ //in passwordMap
        fmt.Printf("Website: %s\n", site) // print the website
        for _, entry := range entries{ // in entries
            fmt.Printf("\t %s \t %s\n", entry.user, entry.password) //print the username and the password
        }
    }
}
// ------------------------------------------------------------------------------------
// addEntry() 
// promts the user to add an Entry
func addEntry(){
    fmt.Print("Enter the site, username, and password (separated by spaces): ") // Prompt the user

    var site, username, password string // Variables to store the users input
    fmt.Scanln(&site, &username, &password) // Get user input

    // Check for duplicate values in the map,.
    // If there is, print an error
    if isDup(site, username){
        fmt.Println("**Error: Attempting to add a duplicate entry. Try again.")
        return
    }
    addEntryToMap(site, username, password) //add it to the map
}
// ------------------------------------------------------------------------------------
// isDup(site, user string) bool 
// Helper function that returns true or false if there are duplicates in the map
func isDup(site, user string) bool {
    entries := passwordMap[site] // Get current entries
    for _, entry := range entries {  
        if entry.user == user {
            return true // Found
        }
    }
    return false // Not found
}
// ------------------------------------------------------------------------------------
// removeEntry() 
// Promts the user to remove an entry from the map
func removeEntry(){
    fmt.Print("Enter the site and username (separated by spaces, username optional): ")
    var site, username string
    numRead, _ := fmt.Scanln(&site, &username) // Read one or two inputs

    entries, exists := passwordMap[site]
    if !exists { // site doesn't exist 
        fmt.Println("**Error: Attempt to remove a website that does not exist in the map. Try again.")
        return
    }

    if numRead == 1 {
        // user only entered site
        if len(entries) > 1 { // Multiple users under the site
            fmt.Println("**Error: Attempt to remove multiple users. Try again.")
        } else{ // Only one user
            delete(passwordMap, site) // Delete the user
        }
    } else{
        // user entered site and username
        err := removeUserFromSite(site, username)
        if err != nil{
            fmt.Println(err.Error()) // Print error
        }
    }
}
// ------------------------------------------------------------------------------------
// removeUserFromSite(site, username string) error
// This helper function tries to remove a username from a site
// If user is found and removed, returns nil
// otherwise, returns the error
func removeUserFromSite(site, username string) error{
    entries := passwordMap[site] // List of entries
    
    index := -1 // Track index
    for i, entry := range entries{
        if entry.user == username{
            index = i // Found matching username
            break // Break out of the loop
        }
    }
    if index == -1{
        return fmt.Errorf("**Error: Attempt to remove a username that does not exist in the map. Try again.")
    }

    // to remove the entry, we swap with the last element and then remove it
    entries[index] = entries[len(entries)-1]
    passwordMap[site] = entries[:len(entries)-1]

    if len(passwordMap[site]) == 0{ //if there are no users left
        delete(passwordMap, site) // remove the website too
    }
    return nil //returned with no errors
}