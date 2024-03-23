package main

import (
	"image"
	"log/slog"
	"strings"

	"github.com/FACorreiaa/image-pipeline/processing"
)

type Job struct {
	InputPath string
	Image     image.Image
	OutPath   string
}

func loadImage(paths []string) <-chan Job {
	out := make(chan Job)
	go func() {
		for _, p := range paths {
			println(p)
			job := Job{InputPath: p,
				OutPath: strings.Replace(p, "images/", "images/out/", 1)}
			println(job.Image)

			job.Image, _ = processing.ReadImage(p)
			out <- job
		}
		close(out)

	}()
	return out
}

func resize(input <-chan Job) <-chan Job {
	out := make(chan Job)
	go func() {
		for job := range input {
			job.Image = processing.Resize(job.Image)
			out <- job
		}
		close(out)
	}()
	return out
}

func convertToGraycale(input <-chan Job) <-chan Job {
	out := make(chan Job)
	go func() {
		for job := range input {
			job.Image = processing.Grayscale(job.Image)
			out <- job
		}
		close(out)
	}()
	return out
}

func saveImage(input <-chan Job) <-chan bool {
	out := make(chan bool)
	go func() {
		for job := range input {
			processing.WriteImage(job.OutPath, job.Image)
			out <- true
		}
		close(out)
	}()
	return out
}

func main() {
	imagePaths := []string{
		"images/image1.jpeg",
		"images/image2.jpeg",
		"images/image3.jpeg",
		"images/image4.jpeg",
	}

	channel1 := loadImage(imagePaths)
	channel2 := resize(channel1)
	channel3 := convertToGraycale(channel2)
	writeResults := saveImage(channel3)

	for ok := range writeResults {
		if ok {
			slog.Info("Done!")
		} else {
			slog.Warn("Error!")
		}
	}
}
