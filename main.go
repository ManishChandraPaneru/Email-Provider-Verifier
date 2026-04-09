package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main(){

	scanner := bufio.NewScanner(os.Stdin)

	heading := "This program only checks if the domain has proper infra set up. Personal mails can't be verified with it."
	heading = strings.ToUpper(heading)
	fmt.Println(heading)

	fmt.Println("Enter email provider")
	for scanner.Scan(){
		checkDomain(scanner.Text())
	}

	if err := scanner.Err(); err != nil{
		log.Fatal("Error : could not read from input : %v\n",err)
	}
}

func checkDomain(domain string){

	var hasMX, hasSPF, hasDMARC bool
	var spfRecord,dmarcRecord string

	mxRecords, err := net.LookupMX(domain)

	if err != nil{
		log.Printf("Error: %v\n",err)
	}
	if len(mxRecords) > 0{
		hasMX = true
	}

	txtRecords, err := net.LookupTXT(domain)
	if err != nil{
		log.Printf("Error: %v\n",err)
	}
	
	for _, record := range txtRecords{
		if strings.HasPrefix(record,"v=spf1"){
			hasSPF = true
			spfRecord = record
			break
		}
	}

	dmarcRecords, err := net.LookupTXT("_dmarc."+domain)

	if err != nil{
		log.Printf("Error: %v\n",err)
	}

	for _, record := range dmarcRecords{
		if strings.HasPrefix(record,"v=DMARC1"){
			hasDMARC=true
			dmarcRecord= record
			break
		}
	}

	fmt.Printf("Domain - %v\nHas MX? - %v\nHas SPF? - %v\nSPF Record - %v\nHas DMARC? - %v\nDMARC Record - %v",domain,hasMX,hasSPF,spfRecord,hasDMARC,dmarcRecord)
}