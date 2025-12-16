# xpath

`xpath` is a small binary that allows you to evaluate XPath expressions against XML documents from the command line. It's like `grep`, but for XML, and it's meant for systems that lack other typical XML processing tools.

## Installation

```shell
go install github.com/KarelKubat/xpath@latest
```

## Usage

```shell
xpath [options] <xpath-expression> [file...]
```

Just type `xpath` without anything, it'll tell you what to do. For example, given the following XML file `example.xml`:

```xml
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
</library>
```

Then:

- `xpath '//book/title' example.xml` prints the title of the book.
- `xpath '//book/@available' example.xml` prints the value of the `available` attribute of the book.
- `xpath '//book/character[name="Snoopy"]/qualification' example.xml` prints Snoopy's qualification.

**NOTE:** The `xpath` tool currently supports only a subset of XPath 1.0 expressions. E.g., `count()`, `starts-with()`, and similar functions are not supported.
