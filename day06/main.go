package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Zallu35/AoC2026/utils"
)

const (
	LightToID             = "2026"
	GivenXCoordinateOne   = 47
	GivenYCoordinateOne   = 30
	GivenXCoordinateTwo   = 29
	GivenYCoordinateTwo   = 59
	GivenXCoordinateThree = 56
	GivenYCoordinateThree = 35
)

func main() {
	inputData, err := utils.GetInputDataAsStrings("./inputs/day06/inputData")
	if err != nil {
		fmt.Printf("Error reading inputData file: %v\n", err)
		return
	}
	stepOneOut := stepOne(inputData)
	fmt.Printf("Step one output: %v\n", stepOneOut)
}

func stepOne(inputData []string) string {
	lightLinks := parseInputData(inputData) //map of all lights where light number is the key and a slice of every link to said light is the value
	cornerLights := []string{}              //need to Identify corners to define an edge
	for light, links := range lightLinks {
		if len(links) == 2 { //corner lights have 2 links
			cornerLights = append(cornerLights, light)
		}
	}
	workingEdge := makeEdge(lightLinks, cornerLights[0], lightLinks[cornerLights[0]][0]) //This represents one edge of the square, doesn't matter which one so it's initialized with any corner and any single link of that corner
	centerDist := len(workingEdge) / 2                                                   //used to find the starting light of our logic and to know how far to travel to get to the center
	startingLight := workingEdge[centerDist]
	return findCenterLight(lightLinks, workingEdge, startingLight, centerDist)
}

func parseInputData(inputData []string) map[string][]string {
	lightLinks := make(map[string][]string)
	for _, line := range inputData {
		baseSplit := strings.Split(line, "-")           //splits first light number off as the root link
		secondSplit := strings.Split(baseSplit[1], ",") //separates the links to iterate over
		for _, link := range secondSplit {
			if !slices.Contains(lightLinks[baseSplit[0]], link) { //check for duplication (duplicates in the slice will ruin later logic) then add the link to the map
				lightLinks[baseSplit[0]] = append(lightLinks[baseSplit[0]], link)
			}
			if !slices.Contains(lightLinks[link], baseSplit[0]) { //adding both ways for future logic and consistency
				lightLinks[link] = append(lightLinks[link], baseSplit[0])
			}
		}
	}
	return lightLinks
}

func findCenterLight(lightMap map[string][]string, edge []string, currentLight string, remainingLen int) string {
	if remainingLen <= 0 { //exit condition, when the remaining distance to travel is 0 we've reached the center light
		return currentLight
	}
	currentLightLinks := lightMap[currentLight] //we need these to find our next light moving toward the center
	nextLight := ""
	for _, light := range currentLightLinks { //this finds the link that's in the direction of the center by checking against the slice with the edge lights
		inEdge := slices.Contains(edge, light)
		if !inEdge {
			nextLight = light
		}
	}
	nextEdge := []string{currentLight}    //initialized with the current light so when we move to the next light we don't accidentally move backwards
	nextLightLinks := lightMap[nextLight] //we need these to define our next edge
	for _, light := range edge {          //looping through the current edge to cross reference
		edgeLightLinks := lightMap[light] //said cross reference
		for _, link := range edgeLightLinks {
			match := slices.Contains(nextLightLinks, link) //this logic will add any lights found in both link slices to our slice for the next edge
			if match {
				nextEdge = append(nextEdge, link)
			}
		}
	}
	return findCenterLight(lightMap, nextEdge, nextLight, remainingLen-1)
}

func makeEdge(lightMap map[string][]string, cornerID, firstLink string) []string {
	workingEdge := []string{cornerID, firstLink}
	for i := 1; ; i++ { //this loop will build the slice representing our edge
		if len(lightMap[workingEdge[i]]) == 2 { //if the most recent light is a corner light we're done defining the edge
			break
		}
		potentials := lightMap[workingEdge[i]] //one of the links of our current light (last in the slice) is the next light on the edge
		for _, light := range potentials {
			if light == workingEdge[i-1] { //first check skips the light already in the workingEdge to prevent infinte loops
				continue
			}
			if len(lightMap[light]) < 4 { //lights that aren't corners or edges will have four links, this one condition adds an edge or corner to the slice
				workingEdge = append(workingEdge, light)
				break //once we've found the next light we can exit the loop
			}
		}
	}
	return workingEdge
}

func stepTwo(InputData []string) string {
	lightLinks := parseInputData(InputData)
	cornerLights := []string{} //need to Identify corners to define an edge
	for light, links := range lightLinks {
		if len(links) == 2 { //corner lights have 2 links
			cornerLights = append(cornerLights, light)
		}
	}
	edge0 := makeEdge(lightLinks, cornerLights[0], lightLinks[cornerLights[0]][0]) //initial edge can be with either link
	lastIndex := len(edge0) - 1

	cornerOneLink := lightLinks[edge0[lastIndex]][0] //get the corner from the end of the previous edge
	if slices.Contains(edge0, cornerOneLink) {       //make sure the link isn't in the last edge so we don't rebuild it
		cornerOneLink = lightLinks[edge0[lastIndex]][1]
	}
	edge1 := makeEdge(lightLinks, cornerLights[1], cornerOneLink) //make the new edge

	cornerTwoLink := lightLinks[edge1[lastIndex]][0] //repeat for the other two edges
	if slices.Contains(edge1, cornerTwoLink) {
		cornerTwoLink = lightLinks[edge1[lastIndex]][1]
	}
	edge2 := makeEdge(lightLinks, cornerLights[2], cornerTwoLink)

	cornerThreeLink := lightLinks[edge2[lastIndex]][0]
	if slices.Contains(edge2, cornerThreeLink) {
		cornerThreeLink = lightLinks[edge2[lastIndex]][1]
	}
	edge3 := makeEdge(lightLinks, cornerLights[3], cornerThreeLink)

	edges := [][]string{edge0, edge1, edge2, edge3} //putting them in a slice to loop over
	bottomIndex := 5                                //whatever value this and the next variable become will be the edge number that corresponds to the bottom and left sides of the square
	leftIndex := 5
	foundX := false //using these to exit the loop
	foundY := false
	for foundX && foundY {
		for i, edge := range edges {
			if foundX && foundY {
				break
			}
			checkX := findCenterLight(lightLinks, edge, edge[GivenXCoordinateOne-1], GivenYCoordinateOne)
			if checkX == "1" {
				foundX = true
				bottomIndex = i
			}
			checkY := findCenterLight(lightLinks, edge, edge[GivenYCoordinateOne-1], GivenXCoordinateOne)
			if checkY == "1" {
				foundY = true
				leftIndex = i
			}
		}
		if !foundX || !foundY {
			slices.Reverse(edge0)
			slices.Reverse(edge1)
			slices.Reverse(edge2)
			slices.Reverse(edge3)
		}
	}

	return ""
}

func findDistToEdge(lightMap map[string][]string, lastLinks []string, currentLight string, currentDistanceTraveled int) string {
	newLinks := lightMap[currentLight] //our next light will be in this list and not in lastLinks
	linksToPass := []string{}          //the links to pass on to the next recursion call
	nextLight := ""
	for _, link := range newLinks {
		if !slices.Contains(lastLinks, link) {
			nextLight = link
		}
	}
}
