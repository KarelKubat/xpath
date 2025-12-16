package main

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/xmlpath.v2"
)

const (
	exampleXml = `
<library>
  <!-- Great book. -->
  <book id="b0836217462" available="true">
    <isbn>0836217462</isbn>
    <title lang="en">Being a Dog Is a Full-Time Job</title>
    <quote>I'd dog paddle the deepest ocean.</quote>
    <author id="CMS">
      <?echo "go rocks"?>
      <name>Charles M Schulz</name>
      <born>1922-11-26</born>
      <dead>2000-02-12</dead>
    </author>
    <character id="PP">
      <name>Peppermint Patty</name>
      <born>1966-08-22</born>
      <qualification>bold, brash and tomboyish</qualification>
    </character>
    <character id="Snoopy">
      <name>Snoopy</name>
      <born>1950-10-04</born>
      <qualification>extroverted beagle</qualification>
    </character>
  </book>
</library>`

	usage = `
Welcome to xpath - grep for XML using XPath expressions.

Usage: xpath <xpath-expression> <xml-file(s)> - process all files
   Or: xpath <xpath-expression>               - process stdin
Evaluates the given XPath expression against each provided XML file and prints the matching nodes.

Simple examples of xpath-expressions:
  /library/book/isbn - go from root library, to book elements, to isbn
  //isbn - find all isbn elements in the document
  //author[@id='CMS']/born - find all author nodes with an attribute id equal to CMS, then descend to born
You can run these examples on the sample XML provided with the -example flag, as in:
  xpath -example | xpath "//author[@id='CMS']/born"
For more information on xpath expressions, see e.g. https://quickref.me/xpath.html

Supported flags:
`
)

var (
	flagExample          = flag.Bool("example", false, "Show sample XML that the above xpath-expressions can be tested on, then exit")
	flagNoFilename       = flag.Bool("h", false, "Suppress the prefixing of filenames on output, default with multiple files")
	flagFilenameOnly     = flag.Bool("l", false, "Print only filenames of files with matches")
	flagNonMatchingFiles = flag.Bool("L", false, "Print only filenames of files without matches")
)

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, usage)
		flag.PrintDefaults()
		os.Exit(1)
	}
	flag.Parse()

	if *flagExample {
		fmt.Println(exampleXml)
		os.Exit(0)
	}
	if flag.NArg() < 1 {
		flag.Usage()
	}

	path, err := xmlpath.Compile(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling XPath expression: %v\n", err)
		os.Exit(1)
	}

	errSeen := false
	if flag.NArg() == 1 {
		if err := processFile("stdin", os.Stdin, path); err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
	}

	for _, filename := range flag.Args()[1:] {
		if err := processFilename(filename, path); err != nil {
			errSeen = true
			fmt.Fprintf(os.Stderr, "%v\n", err)
		}
	}
	if errSeen {
		os.Exit(1)
	}
}

func processFilename(filename string, path *xmlpath.Path) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("Error opening file %s: %v", filename, err)
	}
	defer file.Close()
	return processFile(filename, file, path)
}

func processFile(filename string, file *os.File, path *xmlpath.Path) error {
	root, err := xmlpath.Parse(file)
	if err != nil {
		return fmt.Errorf("Error parsing XML file %s: %v", filename, err)
	}

	iter := path.Iter(root)
	found := false
	for iter.Next() {
		if *flagFilenameOnly {
			fmt.Println(filename)
			return nil
		}
		if len(os.Args) > 3 && !*flagNoFilename {
			fmt.Printf("%s: ", filename)
		}
		fmt.Println(iter.Node().String())
	}
	if !found && *flagNonMatchingFiles {
		fmt.Println(filename)
	}
	return nil
}
