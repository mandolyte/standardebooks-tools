# README

This code was written for the project Genji. Specification below which was used by Gemini to create the conversion code.

---

# Specification

## Background

This code is needed to convert the XML fragment which has table row elements to a list format. Write this code in the Go programming language and name it "dramatis-tbl-to-list.go". 

## Input

The input will be a file, an XML fragment, containing only  "tr" and "td" elements. Here are a few row examples:

```
					<tr>
						<td class="leftt smcap">Aoi, Princess</td>
						<td class="leftt">Genji’s wife.</td>
					</tr>
					<tr>
						<td class="leftt smcap">Asagao, Princess</td>
						<td class="leftt">Daughter of Prince Momozono. Courted in vain by Genji from his 17th year onward.</td>
					</tr>
					<tr>
						<td class="leftt smcap">Emperor, The</td>
						<td class="leftt">Genji’s father.</td>
					</tr>
                    <tr>
						<td class="leftt smcap">Murasaki</td>
						<td class="leftt">Child of Prince Hyōbukyō. Adopted by Genji. Becomes his second wife.</td>
                    </tr>    
					<tr>
						<td class="leftt"><span class="smcap">Suyetsumu, Lady</span> (Suyetsumuhana)</td>
						<td class="leftt">Daughter of Prince Hitachi; the red-nosed lady.</td>
					</tr>
                    <tr>
                    	<td class="leftt smcap">Ōmiya, Princess</td>
                    	<td class="leftt">Mother of Aoi and Tō no Chūjō. Sister of the Old Emperor.</td>
                    </tr>
                                    
```

The input filename will be simply "input.txt"

## Output

The output file will be named simply: "output.txt"

The output file will combine the text content of the two "td" elements for each "tr" element and produce using the example above the following:

```
<li><p>Aoi, Princess: Genji's wife</p></li>
<li><p>Asagao, Princess: Daughter of Prince Momozono; Courted in vain by Genji from his 17th year onward</p></li>
<li><p>Emperor, The: Genji's father</p></li>
<li><p>Murasaki: Child of Prince Hyōbukyō; Adopted by Genji; Becomes his second wife</p></li> 
<li><p><span class="smcap">Suyetsumu, Lady</span> (Suyetsumuhana): Daughter of Prince Hitachi; the red-nosed lady</p></li> 
<li><p>Ōmiya, Princess: Mother of Aoi and Tō no Chūjō; Sister of the Old Emperor</p></li>
```

Here are the conversions needed:

1. The first "td" of each "tr" becomes the text after the initial `<li><p>`
2. If there is content in the second "td" in the "tr", then a colon comes next.
3. The content of the second "td" follows the colon.
4. If there are mulitple sentences in the second "td" content, replace the periods with semi-colons.
5. Remove any trailing periods at the end.
6. Finally, the close of the "p" and "li" elements is output, namely: `</p></li>`, followed by a new line.
7. Do not normalize curly braces.
8. If the content of the "td" elements contain XML markup, retain it as-is.
9. Any string content inside curly quotes should be left as-is.
