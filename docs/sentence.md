# Show the structure of a sentence

The words “John hit the ball” can be grouped into a
[constituency tree](https://en.wikipedia.org/wiki/Parse_tree#Constituency-based_parse_trees).
Here the verb phrase `VP` contains the verb `hit` and the noun phrase
`the ball`. Start with those groups already marked.

```text
[S [N John] [VP [V hit] [NP [D the] [N ball]]]]
```

Pass the bracketed text to `symbolic.Parse` as in the
[first example](../README.md#read-an-expression). Each bracket pair
becomes a list. Its first symbol gives the label for the group.
The [XML example](../_example/xml_format/xml_format_example.go) shows
how to print a tag for each node type. With this input, the outermost
list represents the file and the next list represents the sentence.

```xml
<list>
  <list>
    <symbol>S</symbol>
    <list>
      <symbol>N</symbol>
      <symbol>John</symbol>
    </list>
    <list>
      <symbol>VP</symbol>
      <list>
        <symbol>V</symbol>
        <symbol>hit</symbol>
      </list>
      <list>
        <symbol>NP</symbol>
        <list>
          <symbol>D</symbol>
          <symbol>the</symbol>
        </list>
        <list>
          <symbol>N</symbol>
          <symbol>ball</symbol>
        </list>
      </list>
    </list>
  </list>
</list>
```

The printer illustrates traversal. Use an XML encoder if you need to
escape arbitrary text.
