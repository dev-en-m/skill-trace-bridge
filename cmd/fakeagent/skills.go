package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gopkg.in/yaml.v3"
)

type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Dir         string `yaml:"-"`
	Hash        string `yaml:"-"`
}

func discoverSkills(root string) ([]Skill, error) {
	paths, err := filepath.Glob(filepath.Join(root, "*", "SKILL.md"))
	if err != nil {
		return nil, err
	}
	var skills []Skill
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		parts := bytes.SplitN(data, []byte("---"), 3) // "", frontmatter, body
		var s Skill
		if len(parts) < 3 || yaml.Unmarshal(parts[1], &s) != nil {
			continue // not a valid skill: skip it
		}
		s.Dir = filepath.Dir(p)
		skills = append(skills, s)
	}
	return skills, nil
}

// pickSkill is our fake "model": it picks the first skill whose description mentions the task.
func pickSkill(ctx context.Context, task string, skills []Skill) (Skill, bool) {
	_, span := tracer.Start(ctx, "execute_tool pick_skill", trace.WithAttributes(
		attribute.String("gen_ai.operation.name", "execute_tool"),
		attribute.String("gen_ai.tool.name", "pick_skill"),
		attribute.String("gen_ai.tool.call.arguments", fmt.Sprintf(`{"task":%q}`, task)),
	))
	defer span.End()

	for _, s := range skills {
		if strings.Contains(strings.ToLower(s.Description), task) {
			return s, true
		}
	}
	return Skill{}, false
}

func loadSkill(ctx context.Context, s Skill) error {
	abs, _ := filepath.Abs(s.Dir)
	_, span := tracer.Start(ctx, "execute_tool load_skill", trace.WithAttributes(
		attribute.String("gen_ai.operation.name", "execute_tool"),
		attribute.String("gen_ai.tool.name", "load_skill"),
		attribute.String("gen_ai.skill.name", s.Name),
		attribute.String("gen_ai.skill.description", s.Description),
		attribute.String("gen_ai.skill.source.uri", "file://"+abs),
		attribute.String("skillbridge.skill.content_hash", s.Hash),
	))
	defer span.End()

	if _, err := os.ReadFile(filepath.Join(s.Dir, "SKILL.md")); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "skill load failed")
		return err
	}
	return nil
}

// installedSkills lists every folder under root, valid or not: the "class list".
func installedSkills(root string) []string {
	dirs, _ := filepath.Glob(filepath.Join(root, "*", ""))
	var names []string
	for _, d := range dirs {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			names = append(names, filepath.Base(d))
		}
	}
	return names
}
