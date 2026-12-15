package cmd

import "github.com/wkqco33/go-updater/internal/cli"

var privateCmd = &cli.Command{
	Use:   "private",
	Short: "프라이빗 Go 모듈 캐시를 관리합니다.",
	Long: `프라이빗 Go 모듈 캐시 설정, 동기화, 환경변수 출력, 정리를 다룹니다.

예시:
  gu private config init                 기본 설정 파일 생성
  gu private sync github.com/acme/lib@v1.2.3  모듈을 캐시에 적재
  gu private env                         캐시 재사용 환경변수 출력
  gu private clean --all                 캐시와 메타데이터 정리

문서: ` + docsURL + `
이슈: ` + issuesURL,
	Args: cli.NoArgs,
	RunE: func(cmd *cli.Command, args []string) error {
		cmd.Help()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(privateCmd)
}
