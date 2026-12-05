package social

import "github.com/praneethravuri/vulcan/internal/registry"

func Register(reg *registry.Registry) {
	reg.MustRegister("caption-formatter", captionFormatter)
	reg.MustRegister("hashtag-formatter", hashtagFormatter)
	reg.MustRegister("line-break-formatter", lineBreakFormatter)
	reg.MustRegister("thread-splitter", threadSplitter)
	reg.MustRegister("social-character-counter", socialCharacterCounter)
	reg.MustRegister("social-image-maker", socialImageMaker)
	reg.MustRegister("social-image-resizer", socialImageResizer)
	reg.MustRegister("profile-picture-maker", profilePictureMaker)
	reg.MustRegister("instagram-post-image", instagramPostImage)
	reg.MustRegister("instagram-story-image", instagramStoryImage)
	reg.MustRegister("linkedin-banner-image", linkedinBannerImage)
	reg.MustRegister("linkedin-post-image", linkedinPostImage)
	reg.MustRegister("x-header-image", xHeaderImage)
	reg.MustRegister("x-post-image", xPostImage)
	reg.MustRegister("youtube-banner-image", youtubeBannerImage)
	reg.MustRegister("youtube-thumbnail-image", youtubeThumbnailImage)
}
