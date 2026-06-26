package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"examtopics-downloader/internal/fetch"
	"examtopics-downloader/internal/utils"
)

func main() {
	provider := flag.String("p", "google", "Name of the exam provider (default -> google)")
	grepStr := flag.String("s", "", "String to grep for in discussion links")
	outputPath := flag.String("o", "examtopics_output.md", "Optional path of the file where the data will be outputted")
	fileType := flag.String("type", "md", "Optionally include file type (default -> .md)")
	commentBool := flag.Bool("c", false, "Optionally include all the comment/discussion text")
	examsFlag := flag.Bool("exams", false, "Optionally show all the possible exams for your selected provider and exit")
	saveUrls := flag.Bool("save-links", false, "Optional argument to save unique links to questions")
	noCache := flag.Bool("no-cache", false, "Optional argument, set to disable looking through cached data on github")
	token := flag.String("t", "", "Optional argument to make cached requests faster to gh api")
	allExams := flag.Bool("all-exams", false, "Optional argument to download all exams for a provider and group them by exam")
	flag.Parse()

	if *allExams {
		*grepStr = ""
		*noCache = true // Disable cache since we want all real-time questions
	}

	if *examsFlag {
		exams := fetch.GetProviderExams(*provider)
		fmt.Printf("Exams for provider '%s'\n\n", *provider)
		for _, exam := range exams {
			fmt.Println(utils.AddToBaseUrl(exam))
		}
		os.Exit(0)
	}

	if *grepStr == "" {
		log.Printf("running without a valid string to search for with -s, (no_grep_str)!")
	}

	if !*noCache {
		links := fetch.GetCachedPages(*provider, *grepStr, *token)
		if len(links) > 0 {
			utils.WriteData(links, *outputPath, *commentBool, *fileType)
			fmt.Printf("Successfully saved cached output to %s (filetype: %s).\n", *outputPath, *fileType)
			os.Exit(0)
		}
	}

	fmt.Println("Going to manual scraping, cached data failed or bypassed.")
	links := fetch.GetAllPages(*provider, *grepStr)

	if *saveUrls {
		// Just save links logic (unchanged)
		fmt.Println("Saving links functionality is only available inside utils.WriteData for now.")
	}

	if *allExams {
		grouped := utils.GroupQuestionsByExam(links)
		// A simple way to prefix is just replacing the filename in outputPath
		for code, examData := range grouped {
			// e.g. if outputPath is "output/exam.md", we want "output/microsoft_az-900.md"
			// To keep it simple, we can just prefix with the folder if there's a slash.
			parts := strings.Split(*outputPath, "/")
			prefix := ""
			if len(parts) > 1 {
				prefix = strings.Join(parts[:len(parts)-1], "/") + "/"
			}
			outPath := fmt.Sprintf("%s%s_%s.%s", prefix, *provider, code, *fileType)
			utils.WriteData(examData, outPath, *commentBool, *fileType)
			fmt.Printf("Successfully saved output for exam %s to %s\n", code, outPath)
		}
	} else {
		utils.WriteData(links, *outputPath, *commentBool, *fileType)
		fmt.Printf("Successfully saved output to %s (filetype: %s).\n", *outputPath, *fileType)
	}
}
