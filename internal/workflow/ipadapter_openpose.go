package workflow

import (
	"fmt"
)

type WorkflowParams struct {
	ReferenceImages []string
	Prompt          string
	NegativePrompt  string
	PoseType        string
	PoseImage       string
	Width           int
	Height          int
	Seed            int64
	NumImages       int
}

// BuildIPAdapterOpenPose constructs a ComfyUI workflow JSON for
// IP-Adapter FaceID Plus V2 + ControlNet OpenPose + SDXL.
func BuildIPAdapterOpenPose(params WorkflowParams) map[string]interface{} {
	w := make(map[string]interface{})

	// Node 1: Load SDXL Checkpoint
	w["1"] = node("CheckpointLoaderSimple", map[string]interface{}{
		"ckpt_name": "sd_xl_base_1.0.safetensors",
	})

	// Node 2: CLIP Text Encode (Positive)
	w["2"] = node("CLIPTextEncode", map[string]interface{}{
		"text": params.Prompt,
		"clip": link("1", 1),
	})

	// Node 3: CLIP Text Encode (Negative)
	w["3"] = node("CLIPTextEncode", map[string]interface{}{
		"text": params.NegativePrompt,
		"clip": link("1", 1),
	})

	// Node 4: Empty Latent Image
	w["4"] = node("EmptyLatentImage", map[string]interface{}{
		"width":      params.Width,
		"height":     params.Height,
		"batch_size": params.NumImages,
	})

	// Node 5: Load IP-Adapter FaceID Plus V2
	w["5"] = node("IPAdapterModelLoader", map[string]interface{}{
		"ipadapter_file": "ip-adapter-faceid-plusv2_sdxl.bin",
	})

	// Node 6: Load InsightFace
	w["6"] = node("IPAdapterInsightFaceLoader", map[string]interface{}{
		"provider":   "CPU",
		"model_name": "buffalo_l",
	})

	// Node 16: Load CLIP Vision model
	w["16"] = node("CLIPVisionLoader", map[string]interface{}{
		"clip_name": "CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors",
	})

	// Node 7: Load reference image (primary)
	refImage := params.ReferenceImages[0]
	w["7"] = node("LoadImage", map[string]interface{}{
		"image": refImage,
	})

	// Node 8: Apply IP-Adapter FaceID
	ipAdapterInputs := map[string]interface{}{
		"model":          link("1", 0),
		"ipadapter":      link("5", 0),
		"image":          link("7", 0),
		"insightface":    link("6", 0),
		"clip_vision":    link("16", 0),
		"weight":          0.85,
		"weight_faceidv2": 1.0,
		"weight_type":     "linear",
		"combine_embeds":  "concat",
		"start_at":        0.0,
		"end_at":          1.0,
		"embeds_scaling":  "V only",
	}
	w["8"] = node("IPAdapterFaceID", ipAdapterInputs)

	// Determine the model output - either from IP-Adapter or through ControlNet
	modelOutput := "8"

	// Node 9: ControlNet OpenPose (conditional on pose)
	if params.PoseType != "" || params.PoseImage != "" {
		// Load ControlNet model
		w["9"] = node("ControlNetLoader", map[string]interface{}{
			"control_net_name": "controlnet-openpose-sdxl-1.0.safetensors",
		})

		// Load pose image
		poseImage := params.PoseImage
		if poseImage == "" {
			poseImage = fmt.Sprintf("poses/%s.png", params.PoseType)
		}
		w["10"] = node("LoadImage", map[string]interface{}{
			"image": poseImage,
		})

		// Apply OpenPose preprocessor
		w["11"] = node("OpenposePreprocessor", map[string]interface{}{
			"image":                   link("10", 0),
			"detect_hand":             "enable",
			"detect_body":             "enable",
			"detect_face":             "enable",
			"resolution":              params.Width,
		})

		// Apply ControlNet
		w["12"] = node("ControlNetApplyAdvanced", map[string]interface{}{
			"positive":    link("2", 0),
			"negative":    link("3", 0),
			"control_net": link("9", 0),
			"image":       link("11", 0),
			"strength":    0.7,
			"start_percent": 0.0,
			"end_percent":   0.8,
		})

		// KSampler with ControlNet conditioning
		w["13"] = node("KSampler", map[string]interface{}{
			"model":         link(modelOutput, 0),
			"positive":      link("12", 0),
			"negative":      link("12", 1),
			"latent_image":  link("4", 0),
			"seed":          params.Seed,
			"steps":         30,
			"cfg":           7.0,
			"sampler_name":  "euler_ancestral",
			"scheduler":     "normal",
			"denoise":       1.0,
		})

		// VAE Decode
		w["14"] = node("VAEDecode", map[string]interface{}{
			"samples": link("13", 0),
			"vae":     link("1", 2),
		})

		// Save Image
		w["15"] = node("SaveImage", map[string]interface{}{
			"images":          link("14", 0),
			"filename_prefix": "figmaigen",
		})
	} else {
		// Without ControlNet - simpler pipeline
		// KSampler
		w["13"] = node("KSampler", map[string]interface{}{
			"model":         link(modelOutput, 0),
			"positive":      link("2", 0),
			"negative":      link("3", 0),
			"latent_image":  link("4", 0),
			"seed":          params.Seed,
			"steps":         30,
			"cfg":           7.0,
			"sampler_name":  "euler_ancestral",
			"scheduler":     "normal",
			"denoise":       1.0,
		})

		// VAE Decode
		w["14"] = node("VAEDecode", map[string]interface{}{
			"samples": link("13", 0),
			"vae":     link("1", 2),
		})

		// Save Image
		w["15"] = node("SaveImage", map[string]interface{}{
			"images":          link("14", 0),
			"filename_prefix": "figmaigen",
		})
	}

	// Add additional reference images via IPAdapter batch if available
	if len(params.ReferenceImages) > 1 {
		for i, ref := range params.ReferenceImages[1:] {
			nodeID := fmt.Sprintf("%d", 100+i)
			w[nodeID] = node("LoadImage", map[string]interface{}{
				"image": ref,
			})
		}
	}

	return w
}

func node(classType string, inputs map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"class_type": classType,
		"inputs":     inputs,
	}
}

func link(nodeID string, outputIndex int) []interface{} {
	return []interface{}{nodeID, outputIndex}
}
